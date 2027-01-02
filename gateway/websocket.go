package gateway

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// TokenParser 鉴权接口（由 auth.JWTManager 天然实现，避免 gateway 强耦合 auth 包）
type TokenParser interface {
	ParseToken(ctx context.Context, tokenStr string) (uint64, error)
}

// Handler 负责处理 HTTP -> WebSocket 的握手鉴权与协议升级
type Handler struct {
	manager     *Manager
	tokenParser TokenParser
	onMessage   EventHandler // 上行业务消息回调（当前阶段可传 nil，接入私聊消息模块后再传入）
	upgrader    websocket.Upgrader
}

// NewHandler 创建 WebSocket 接入处理器
func NewHandler(manager *Manager, tokenParser TokenParser, onMessage EventHandler) *Handler {
	return &Handler{
		manager:     manager,
		tokenParser: tokenParser,
		onMessage:   onMessage,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  4096,
			WriteBufferSize: 4096,
			// 开发阶段允许本地前端跨域建立 WS 连接（如 localhost:5173 -> 127.0.0.1:8080）
			// TODO: 上线生产环境前，改为校验 Origin 是否在允许的域名白名单内，防止跨站 WS 劫持
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

// Connect 是 Gin 路由入口（如 GET /ws?token=xxx）
// 完整时序：1.提取并校验 JWT -> 2.升级为 WS 连接 -> 3.封装 Client -> 4.先注册连接池 -> 5.启动读写双协程
func (h *Handler) Connect(c *gin.Context) {
	// 1. 提取 Token（浏览器优先走 query 参数 ?token=xxx，同时兼容 Authorization: Bearer 请求头）
	token := extractToken(c)
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
		return
	}

	// 2. 校验 JWT 签名、有效期以及是否已退出登录（黑名单）
	// 必须在 Upgrade 之前完成鉴权，不合法的请求直接返回 401，绝不升级为长连接
	userID, err := h.tokenParser.ParseToken(c.Request.Context(), token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
		return
	}

	// 3. 将当前 HTTP 连接正式升级为 WebSocket 长连接
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		// 注意：Upgrade 失败时 gorilla/websocket 内部已经向 c.Writer 写过 HTTP 错误响应了，
		// 这里不能再调用 c.JSON(...)，只记录日志并返回即可
		log.Printf("[ws] upgrade failed: user_id=%d err=%v", userID, err)
		return
	}

	// 4. 封装 Client，并将 manager.Unregister 注入为断线清理回调
	client := NewClient(userID, conn, h.onMessage, h.manager.Unregister)

	// 5. 必须先注册进连接池，再启动读写协程！
	// 原因：如果先 Start()，极端情况下连接瞬间断开触发 Unregister 会早于 Register，
	// 导致这个已断开的僵尸连接永远残留在 Manager 里
	if !h.manager.Register(client) {
		// 返回 false 说明服务正在优雅停服，直接关掉刚连上来的连接
		client.Close()
		return
	}

	// 6. 注册成功，正式启动 writePump 和 readPump 进入常驻收发与心跳循环
	client.Start()
}

// extractToken 从 Query 参数或 Authorization 请求头中提取 JWT
// 浏览器原生 new WebSocket(url) 无法设置自定义 Header，因此优先读取 ?token=xxx；
// 兼容 Bearer Header 方便后续用 Postman / Apifox 或移动端直接测试
func extractToken(c *gin.Context) string {
	if token := strings.TrimSpace(c.Query("token")); token != "" {
		return token
	}
	header := c.GetHeader("Authorization")
	parts := strings.Fields(header)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}
	return ""
}
