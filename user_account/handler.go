package user_account

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserAccountHandler struct {
	service *UserAccountService
}

func NewUserAccountHandler(server *UserAccountService) *UserAccountHandler {
	return &UserAccountHandler{service: server}
}

// Register 用户注册
func (h *UserAccountHandler) Register(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "解析错误"})
		return
	}
	resp, err := h.service.Register(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, ErrUserAlreadyExist) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户已存在"})
			return
		}
		if errors.Is(err, ErrPhoneNumber) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "电话格式错误"})
			return
		}
		if errors.Is(err, ErrCode) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "验证码错误"})
			return
		}
		if errors.Is(err, ErrPassword) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "密码格式错误"})
			return
		}
		if errors.Is(err, ErrUserName) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户名称重复"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":       "注册成功",
		"account_name": resp.UserName,
		"account_id":   resp.ID,
		"token":        resp.Token,
	})
}

// Login 用户登陆
func (h *UserAccountHandler) Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "解析错误"})
		return
	}
	LoginAccount, err := h.service.Login(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户不存在"}) // 或 http.StatusNotFound
			return
		}
		if errors.Is(err, ErrPhoneNumber) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "电话号码错误"})
			return
		}
		if errors.Is(err, ErrPassword) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "密码错误"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":       "登陆成功",
		"account_name": LoginAccount.UserName,
		"account_id":   LoginAccount.ID,
		"token":        LoginAccount.Token,
	})
}

// UpdatePassword 用户忘记密码
func (h *UserAccountHandler) UpdatePassword(c *gin.Context) {
	var req UpdatePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "解析错误"})
		return
	}
	err := h.service.UpdatePassword(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户不存在"}) // 或 http.StatusNotFound
			return
		}
		if errors.Is(err, ErrPassword) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "密码格式错误"})
			return
		}
		if errors.Is(err, ErrPhoneNumber) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "电话号码错误"})
			return
		}
		if errors.Is(err, ErrCode) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "验证码错误"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "密码更新成功"})
}

// Logout 用户退出登录（受 JWTAuth 中间件保护）
func (h *UserAccountHandler) Logout(c *gin.Context) {
	token := c.GetString("token")
	if err := h.service.Logout(c.Request.Context(), token); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "退出登录失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "退出成功"})
}

func (h *UserAccountHandler) UpdateProfile(c *gin.Context) {
	var req UpdateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "解析错误"})
		return
	}
	userID := c.GetUint64("userID")
	newUserProfile, err := h.service.UpdateUserProfile(c.Request.Context(), userID, &req)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户不存在"})
			return
		}
		if errors.Is(err, ErrUserName) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户名不合法或已被占用"})
			return
		}
		if errors.Is(err, ErrAvatar) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "头像链接过长"})
			return
		}
		if errors.Is(err, ErrSignature) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "个性签名过长"})
			return
		}
		if errors.Is(err, ErrSex) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "性别参数不合法"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status":      "资料更新成功",
		"new_profile": newUserProfile,
	})
}

// GetProfile 查看个人资料
func (h *UserAccountHandler) GetProfile(c *gin.Context) {
	userID := c.GetUint64("userID")
	profile, err := h.service.GetProfile(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户不存在"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"profile": profile})
}

// CheckUserName 实时检测昵称是否已被占用
func (h *UserAccountHandler) CheckUserName(c *gin.Context) {
	name := c.Query("user_name")
	available, err := h.service.CheckUserName(c.Request.Context(), name)
	if err != nil {
		if errors.Is(err, ErrUserName) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户名格式不合法"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"available": available})
}
