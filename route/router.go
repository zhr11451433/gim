package route

import (
	"gim/auth"
	"gim/middleware"
	"gim/user_account"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// RouterConfig 给router提供的配置结构体 按需在里面增加db redis等字段
type RouterConfig struct {
	DB  *gorm.DB
	JWT *auth.JWTManager
}

func NewRoute(cfg RouterConfig) *gin.Engine {
	r := gin.Default()
	r.GET("/", Health)
	//用户的一系列操作
	userAccountRepo := user_account.NewUserAccountRepo(cfg.DB)
	userAccountService := user_account.NewUserAccountService(userAccountRepo, cfg.JWT)
	userAccountHandler := user_account.NewUserAccountHandler(userAccountService)
	userAccount := r.Group("/account")
	{
		//公开路由 不需要jwt
		userAccount.POST("/register", userAccountHandler.Register)
		userAccount.POST("/login", userAccountHandler.Login)
		userAccount.POST("/updatepassword", userAccountHandler.UpdatePassword)
		// 受保护路由：需要携带合法且未退出的 JWT
		authed := userAccount.Group("")
		authed.Use(middleware.JWTAuth(cfg.JWT))
		{
			authed.POST("/logout", userAccountHandler.Logout)
			// 接下来写的查看/修改个人信息也直接放这里！
		}
	}

	return r
}
