package gateway

import (
	"context"
	"encoding/json"
	"fmt"
)

// WebSocket 统一消息类型常量
// 约定格式：<模块>.<动作>，避免业务代码里散落魔法字符串
const (
	//基础连接控制（网关层直接处理）
	TypePing  = "ping"  // 客户端心跳请求
	TypePong  = "pong"  // 服务端心跳响应
	TypeError = "error" // 服务端返回的协议/业务错误帧
	//实时通知（后续好友模块可直接通过 Pusher 推送）
	TypeFriendRequest  = "friend.request"  // 收到新的好友申请
	TypeFriendAccepted = "friend.accepted" // 好友申请被对方同意
	// 聊天消息（下一步私聊/群聊模块使用）
	TypeChatSend = "chat.send" // 客户端上行发送消息
	TypeChatAck  = "chat.ack"  // 服务端落库后回执给发送方（带 msg_id / seq）
	TypeChatPush = "chat.push" // 服务端下行推送消息给接收方
)

// Envelope 是所有 WebSocket 上下行 JSON 帧的统一外层信封
// 关键设计：Data 使用 json.RawMessage（延迟解析）。
// 网关只需要先反序列化外层的 Type 和 ReqID 就能做路由分发，
// 不需要认识具体业务字段，把 Data 原样交给对应业务模块再解析即可。
type Envelope struct {
	Type  string          `json:"type"`             // 消息类型（如 "ping"、"chat.send"）
	ReqID string          `json:"req_id,omitempty"` // 客户端生成的请求/幂等 ID，服务端回执或报错时原样带回
	Data  json.RawMessage `json:"data,omitempty"`   // 具体业务负载 JSON（心跳等无负载消息可省略）
}

// ErrorPayload 是 TypeError 帧中 Data 的标准结构
type ErrorPayload struct {
	Code    string `json:"code"`    // 机器可读错误码，如 "invalid_json" / "unsupported_type"
	Message string `json:"message"` // 给前端或开发者看的错误描述
}

// EventHandler 上行消息业务处理回调函数
// 网关收到非心跳消息后调用它，由外部（如消息路由层）决定怎么处理，
// 从而保持 gateway 包不反向依赖 friend / message 等业务包。
type EventHandler func(ctx context.Context, userID uint64, env *Envelope)

// EncodeEnvelope 将任意业务数据打包为标准 Envelope 的 JSON 字节切片
// 当 data == nil 时，生成的 JSON 不包含 data 字段（例如 pong 帧：{"type":"pong"}）
func EncodeEnvelope(msgType string, reqID string, data any) ([]byte, error) {
	env := Envelope{
		Type:  msgType,
		ReqID: reqID,
	}

	if data != nil {
		raw, err := json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("marshal envelope data failed: %w", err)
		}
		env.Data = raw
	}

	bytes, err := json.Marshal(env)
	if err != nil {
		return nil, fmt.Errorf("marshal envelope failed: %w", err)
	}
	return bytes, nil
}

// EncodeError 快捷构造一条错误帧，供网关遇到非法 JSON 或未知类型时直接回复客户端
func EncodeError(reqID, code, message string) []byte {
	b, err := EncodeEnvelope(TypeError, reqID, ErrorPayload{
		Code:    code,
		Message: message,
	})
	if err != nil {
		// ErrorPayload 仅包含两个 string 字段，正常不会序列化失败，这里兜底防止返回空切片
		return []byte(`{"type":"error","data":{"code":"internal_error","message":"encode error failed"}}`)
	}
	return b
}
