package gateway

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

//负责单条 WebSocket 连接的完整生命周期

const (
	// 单次向客户端写数据的超时时间，防止对方网络半开导致写协程一直卡住
	writeWait = 10 * time.Second

	// 读超时时间：约定前端每 25~30 秒发一次 {"type":"ping"}
	// 超过 70 秒收不到任何消息，ReadMessage 会返回超时错误，从而自动清理僵尸连接
	readWait = 70 * time.Second

	// 限制单条 WS 消息最大为 64KB（图片/视频走 HTTP 上传，WS 只传 JSON，防恶意大包）
	maxMessageSize = 64 * 1024

	// 每个客户端的发送队列缓冲长度
	sendBufferSize = 128

	// 单条上行消息交给业务回调处理的超时时间
	eventHandleTimeout = 10 * time.Second
)

// Client 代表一个已通过 JWT 鉴权的 WebSocket 客户端连接
// 服务端为某个连上来的客户端（浏览器）分配的专属接待员
type Client struct {
	userID    uint64          // 当前连接所属用户 ID
	conn      *websocket.Conn // 底层 WebSocket 连接
	send      chan []byte     // 待发送消息缓冲队列（只由 writePump 消费）
	done      chan struct{}   // 连接关闭信号（用关闭 done 代替 close(send)，彻底杜绝向已关闭 channel 写入 panic）
	closeOnce sync.Once       // 保证 Close() 可被并发调用多次，且只真正关闭一次
	onMessage EventHandler    // 收到非心跳业务帧时的上行回调（由外部注入，可为 nil）
	onClose   func(*Client)   // 连接彻底退出时的清理回调（第 3 步由 Manager 注入 Unregister）
}

// NewClient 创建一个新的客户端连接封装对象
func NewClient(userID uint64, conn *websocket.Conn, onMessage EventHandler, onClose func(*Client)) *Client {
	return &Client{
		userID:    userID,
		conn:      conn,
		send:      make(chan []byte, sendBufferSize),
		done:      make(chan struct{}),
		onMessage: onMessage,
		onClose:   onClose,
	}
}

// UserID 返回该连接归属的用户 ID
func (c *Client) UserID() uint64 {
	return c.userID
}

// Start 启动该连接的读写双协程
// 注意：必须在 Manager.Register(c) 注册完成后再调用 Start()
func (c *Client) Start() {
	go c.writePump()
	go c.readPump()
}

// Send 以非阻塞方式向该连接投递一条待发送消息，返回 true 表示投递成功
func (c *Client) Send(payload []byte) bool {
	// 1. 快速检查连接是否已经关闭（避免 select 随机命中 send）
	select {
	case <-c.done:
		return false
	default:
	}

	// 2. 非阻塞投递消息到发送队列
	select {
	case <-c.done:
		return false
	case c.send <- payload:
		return true
	default:
		// 慢消费者保护：队列已满说明客户端长期读不动（如断网/卡死）
		// 绝不能阻塞推送协程，直接主动断开连接，让客户端重连后拉离线消息
		log.Printf("[ws] send buffer full, closing slow client: user_id=%d", c.userID)
		c.Close()
		return false
	}
}

// Close 幂等关闭连接，安全唤醒并终止 readPump 和 writePump
func (c *Client) Close() {
	c.closeOnce.Do(func() {
		// 先关闭 done 信号：立刻让 writePump 退出，并阻止后续 Send 继续写入
		close(c.done)
		// 再关闭底层 conn：立刻打断阻塞在 conn.ReadMessage() 上的 readPump
		_ = c.conn.Close()
	})
}

// readPump 专门负责从 WebSocket 读取客户端上行消息
// 每个连接只有一个读协程，也是唯一负责调用 onClose 注销连接池的地方
func (c *Client) readPump() {
	defer func() {
		c.Close()
		if c.onClose != nil {
			c.onClose(c)
		}
	}()

	// 限制单条消息最大字节数，超过后 ReadMessage 会直接报错并断开连接
	c.conn.SetReadLimit(maxMessageSize)
	// 设置初始读超时，客户端必须在 readWait 内发来任意消息或心跳
	_ = c.conn.SetReadDeadline(time.Now().Add(readWait))
	// 兼容协议层 Pong 帧：如果某些非浏览器客户端用协议层心跳，也顺手刷新超时时间
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(readWait))
	})

	for {
		msgType, raw, err := c.conn.ReadMessage()
		if err != nil {
			// 区分正常断开与异常断开，减少无意义的报错日志
			if !c.isClosed() && websocket.IsUnexpectedCloseError(err,
				websocket.CloseGoingAway,
				websocket.CloseNormalClosure,
			) {
				log.Printf("[ws] read error: user_id=%d err=%v", c.userID, err)
			}
			return
		}

		// 只要收到客户端发来的任意合法帧，就刷新读超时时间
		_ = c.conn.SetReadDeadline(time.Now().Add(readWait))

		// 按协议约定，所有控制与业务帧均使用文本 JSON 传输
		if msgType != websocket.TextMessage {
			c.Send(EncodeError("", "unsupported_frame", "仅支持 JSON 文本消息"))
			continue
		}

		c.handleRawMessage(raw)
	}
}

// handleRawMessage 解析外层 Envelope 信封并做初步分发
func (c *Client) handleRawMessage(raw []byte) {
	var env Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		c.Send(EncodeError("", "invalid_json", "消息格式必须为合法 JSON"))
		return
	}

	switch env.Type {
	case TypePing:
		// 应用层心跳：原样带回 req_id，回复 {"type":"pong"}
		pong, err := EncodeEnvelope(TypePong, env.ReqID, nil)
		if err == nil {
			c.Send(pong)
		}
	case "":
		c.Send(EncodeError(env.ReqID, "invalid_type", "缺少消息类型 type"))
	default:
		// 非心跳的业务帧（如后续的 chat.send）：转交给外部注册的 EventHandler
		if c.onMessage == nil {
			c.Send(EncodeError(env.ReqID, "unsupported_type", "暂不支持的消息类型: "+env.Type))
			return
		}
		// 同步执行（带超时保护），保证同一连接的上行消息按到达顺序依次处理
		ctx, cancel := context.WithTimeout(context.Background(), eventHandleTimeout)
		c.onMessage(ctx, c.userID, &env)
		cancel()
	}
}

// writePump 是唯一允许调用 c.conn.WriteMessage 的协程（gorilla/websocket 禁止并发写）
func (c *Client) writePump() {
	defer c.Close()

	for {
		select {
		case <-c.done:
			// 连接已关闭，直接退出写协程（不会发生 goroutine 泄漏）
			return
		case msg := <-c.send:
			// 每次写之前设置写超时，防止网络异常导致永久阻塞
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				if !c.isClosed() {
					log.Printf("[ws] write error: user_id=%d err=%v", c.userID, err)
				}
				return
			}
		}
	}
}

// isClosed 判断当前连接是否已触发关闭信号
func (c *Client) isClosed() bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}
