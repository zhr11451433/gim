package friend

import (
	"net/http"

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
	users, err := f.service.userReader.SearchUsers(c.Request.Context(), userID, req.Keyword, req.Limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}
