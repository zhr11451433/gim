package gateway

import (
	"context"
	"log"
	"sync"
)

// Pusher 是网关向业务层暴露的下行推送接口（面向接口解耦）
// 一阶段：由本文件的内存连接池 Manager 直接实现
// 二阶段：替换为 "查 Redis 在线路由 + gRPC 跨节点转发" 实现，业务层零改动
type Pusher interface {
	// PushToUser 向指定用户的所有在线连接推送一条已编码好的 JSON 字节帧
	// 注意：目标用户离线属于正常情况（后续靠历史/离线拉取补齐），不会返回 error
	PushToUser(ctx context.Context, userID uint64, payload []byte) error

	// PushToUsers 批量向多个用户推送同一条消息（适用于群聊消息扩散、多端通知）
	PushToUsers(ctx context.Context, userIDs []uint64, payload []byte) error

	// IsOnline 判断某个用户当前是否至少有一条活跃连接
	IsOnline(userID uint64) bool
}

var _ Pusher = (*Manager)(nil)

// Manager 维护当前节点的所有在线 WebSocket 连接
// 采用 map[userID]map[*Client]struct{} 两层结构：
// 1. 天然支持同一账号多端/多标签页同时在线（开发调试也更方便）
// 2. 天然避免单端顶号时“旧连接退出 defer 误删新连接”的经典并发 Bug
type Manager struct {
	mu      sync.RWMutex
	clients map[uint64]map[*Client]struct{}
	closed  bool // 标记服务是否正在关闭，防止停服期间还有新连接注册进来
}

func NewManager() *Manager {
	return &Manager{
		clients: make(map[uint64]map[*Client]struct{}),
	}
}

// Register 将一条已鉴权的新连接注册进连接池
// 返回 false 表示网关正在停服关闭，调用方应直接关闭该连接
func (m *Manager) Register(c *Client) bool {
	if c == nil {
		return false
	}

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return false
	}

	userClients, ok := m.clients[c.UserID()]
	if !ok {
		userClients = make(map[*Client]struct{})
		m.clients[c.UserID()] = userClients
	}
	userClients[c] = struct{}{}
	connCount := len(userClients)
	m.mu.Unlock()

	log.Printf("[ws] client registered: user_id=%d user_conns=%d", c.UserID(), connCount)
	return true
}

// Unregister 将已断开的连接从连接池中移除（由 Client.readPump 的 defer 触发）
func (m *Manager) Unregister(c *Client) {
	if c == nil {
		return
	}

	m.mu.Lock()
	userClients, ok := m.clients[c.UserID()]
	if !ok {
		m.mu.Unlock()
		return
	}

	delete(userClients, c)
	remaining := len(userClients)
	// 当该用户的所有连接都已断开时，删除外层 map 的 key，防止空 map 长期占用内存
	if remaining == 0 {
		delete(m.clients, c.UserID())
	}
	m.mu.Unlock()

	log.Printf("[ws] client unregistered: user_id=%d remaining_conns=%d", c.UserID(), remaining)
}

// PushToUser 向指定用户的所有在线连接推送消息
func (m *Manager) PushToUser(ctx context.Context, userID uint64, payload []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	// 关键并发规范：只在持锁期间拷贝目标连接快照，立刻解锁后再逐个发送，
	// 避免持锁期间触发慢消费 Close()/Unregister() 导致锁竞争甚至死锁
	m.mu.RLock()
	userClients := m.clients[userID]
	if len(userClients) == 0 {
		m.mu.RUnlock()
		return nil // 用户当前离线，正常返回 nil
	}
	targets := make([]*Client, 0, len(userClients))
	for c := range userClients {
		targets = append(targets, c)
	}
	m.mu.RUnlock()

	for _, c := range targets {
		c.Send(payload)
	}
	return nil
}

// PushToUsers 批量向多个用户推送同一份消息负载（自动对 userIDs 去重）
func (m *Manager) PushToUsers(ctx context.Context, userIDs []uint64, payload []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(userIDs) == 0 {
		return nil
	}

	// 同样采用“锁内拷贝快照 + 锁外发送”策略
	m.mu.RLock()
	seen := make(map[uint64]struct{}, len(userIDs))
	var targets []*Client
	for _, uid := range userIDs {
		if _, dup := seen[uid]; dup {
			continue
		}
		seen[uid] = struct{}{}
		for c := range m.clients[uid] {
			targets = append(targets, c)
		}
	}
	m.mu.RUnlock()

	for _, c := range targets {
		c.Send(payload)
	}
	return nil
}

// IsOnline 检查某个用户是否至少有一条在线连接
func (m *Manager) IsOnline(userID uint64) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.clients[userID]) > 0
}

// OnlineUserCount 返回当前在线用户数（可用于监控或健康检查）
func (m *Manager) OnlineUserCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.clients)
}

// CloseAll 优雅停服时调用：禁止新连接注册，并主动关闭全部现存连接
func (m *Manager) CloseAll() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true

	var all []*Client
	for _, userClients := range m.clients {
		for c := range userClients {
			all = append(all, c)
		}
	}
	// 清空映射，避免后续 Unregister 重复遍历
	m.clients = make(map[uint64]map[*Client]struct{})
	m.mu.Unlock()

	for _, c := range all {
		c.Close()
	}
	log.Printf("[ws] gateway closed all connections: count=%d", len(all))
}
