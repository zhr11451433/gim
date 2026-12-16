package middleware

import (
	"gim/auth"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// JWTAuth 认证中间件
func JWTAuth(manager *auth.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取 Authorization
		header := c.GetHeader("Authorization")
		// 解析 Bearer Token
		parts := strings.Fields(header)
		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "unauthorized",
			})
			return
		}
		// 验证 Token
		userID, err := manager.ParseToken(c.Request.Context(), parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "invalid or expired token",
			})
			return
		}
		// 将用户 ID 存入 Gin Context
		c.Set("userID", userID)
		c.Set("token", parts[1])
		c.Next()
	}
}
