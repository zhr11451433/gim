package friend

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type FriendsHandler struct {
	service *FriendsService
}

func NewFriendsHandler(service *FriendsService) *FriendsHandler {
	return &FriendsHandler{service: service}
}

// SearchUsersReq 用 form tag 配合 ShouldBindQuery 解析 GET 查询参数
type SearchUsersReq struct {
	Keyword string `form:"keyword"`
	Limit   int    `form:"limit"` // 可选，不传时为 0，由后端默认设为 20
}

// SearchUsers 搜索用户（GET /friend/search?keyword=冰糖&limit=20）
func (f *FriendsHandler) SearchUsers(c *gin.Context) {
	var req SearchUsersReq
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "解析错误"})
		return
	}
	userID := c.GetUint64("userID")
	users, err := f.service.SearchUsers(c.Request.Context(), userID, req.Keyword, req.Limit)
	if err != nil {
		writeFriendError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

// HandleRequestReq 同意/拒绝好友申请共用的请求体
type HandleRequestReq struct {
	RequestID uint64 `json:"request_id"`
}

// writeFriendError 将 Service/Repo 层返回的业务错误统一映射为 HTTP 状态码与中文提示
// 好处：
// 1. 避免每个 Handler 方法重复写十几个 if errors.Is(...)
// 2. 语义清晰：400 参数不合法 / 403 无权限 / 404 资源不存在 / 409 状态冲突 / 500 服务内部异常
func writeFriendError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrCannotAddSelf):
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能添加自己为好友"})
	case errors.Is(err, ErrInvalidMessage):
		c.JSON(http.StatusBadRequest, gin.H{"error": "验证消息不能超过128个字符"})
	case errors.Is(err, ErrInvalidRequestID):
		c.JSON(http.StatusBadRequest, gin.H{"error": "好友申请ID不合法"})
	case errors.Is(err, ErrInvalidRemark):
		c.JSON(http.StatusBadRequest, gin.H{"error": "备注名不能超过32个字符"})
	case errors.Is(err, ErrNoPermission):
		c.JSON(http.StatusForbidden, gin.H{"error": "无权处理该好友申请"})
	case errors.Is(err, ErrUserNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
	case errors.Is(err, ErrRequestNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "好友申请不存在"})
	case errors.Is(err, ErrNotFriends):
		c.JSON(http.StatusNotFound, gin.H{"error": "对方不是你的好友"})
	case errors.Is(err, ErrAlreadyFriends):
		c.JSON(http.StatusConflict, gin.H{"error": "你们已经是好友了"})
	case errors.Is(err, ErrRequestAlreadySent):
		c.JSON(http.StatusConflict, gin.H{"error": "已发送过好友申请，请等待对方处理"})
	case errors.Is(err, ErrRequestAlreadyHandled):
		c.JSON(http.StatusConflict, gin.H{"error": "该好友申请已被处理"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}

// SendFriendRequest 发送好友申请（POST /friend/request）
func (f *FriendsHandler) SendFriendRequest(c *gin.Context) {
	var req SendFriendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "解析错误"})
		return
	}
	// 当前用户 ID 一律从 JWT 中间件写入的上下文获取，不信任前端传参
	userID := c.GetUint64("userID")
	resp, err := f.service.SendFriend(c.Request.Context(), userID, req)
	if err != nil {
		writeFriendError(c, err)
		return
	}
	statusMsg := "好友申请已发送"
	if resp.AutoAccepted {
		statusMsg = "对方已向你发送申请，已自动成为好友"
	}
	c.JSON(http.StatusOK, gin.H{
		"status":        statusMsg,
		"auto_accepted": resp.AutoAccepted,
	})
}

// ListReceivedRequests 查看收到的好友申请列表（GET /friend/requests）
func (f *FriendsHandler) ListReceivedRequests(c *gin.Context) {
	userID := c.GetUint64("userID")
	resp, err := f.service.ListReceivedRequests(c.Request.Context(), userID)
	if err != nil {
		writeFriendError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"list":          resp.List,
		"pending_count": resp.PendingCount,
	})
}

// AcceptFriendRequest 同意好友申请（POST /friend/request/accept）
func (f *FriendsHandler) AcceptFriendRequest(c *gin.Context) {
	var req HandleRequestReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "解析错误"})
		return
	}
	userID := c.GetUint64("userID")
	if err := f.service.AcceptFriendRequest(c.Request.Context(), userID, req.RequestID); err != nil {
		writeFriendError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "已同意好友申请"})
}

// RejectFriendRequest 拒绝好友申请（POST /friend/request/reject）
func (f *FriendsHandler) RejectFriendRequest(c *gin.Context) {
	var req HandleRequestReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "解析错误"})
		return
	}
	userID := c.GetUint64("userID")
	if err := f.service.RejectFriendRequest(c.Request.Context(), userID, req.RequestID); err != nil {
		writeFriendError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "已拒绝好友申请"})
}

// ListFriends 查看我的好友列表（GET /friend/list）
func (f *FriendsHandler) ListFriends(c *gin.Context) {
	userID := c.GetUint64("userID")
	friends, err := f.service.ListFriends(c.Request.Context(), userID)
	if err != nil {
		writeFriendError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"friends": friends})
}

// UpdateRemark 修改好友备注名（POST /friend/remark）
func (f *FriendsHandler) UpdateRemark(c *gin.Context) {
	var req UpdateRemarkReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "解析错误"})
		return
	}
	userID := c.GetUint64("userID")
	if err := f.service.UpdateRemark(c.Request.Context(), userID, req); err != nil {
		writeFriendError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "备注修改成功"})
}

// DeleteFriend 删除好友（DELETE /friend/:id）
func (f *FriendsHandler) DeleteFriend(c *gin.Context) {
	// 从 URL 路径中提取 :id 并转为 uint64，非法数字直接返回 400
	friendID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || friendID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "好友ID不合法"})
		return
	}
	userID := c.GetUint64("userID")
	if err := f.service.DeleteFriend(c.Request.Context(), userID, friendID); err != nil {
		writeFriendError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "已删除好友"})
}
