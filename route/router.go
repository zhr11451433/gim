package route

import (
	"context"
	"gim/auth"
	"gim/friend"
	"gim/gateway"
	"gim/middleware"
	"gim/storage"
	"gim/upload"
	"gim/user_account"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// RouterConfig 给router提供的配置结构体 按需在里面增加db redis等字段
type RouterConfig struct {
	DB          *gorm.DB
	JWT         *auth.JWTManager
	RDB         *redis.Client
	Storage     storage.Store
	FFprobePath string
	WSManager   *gateway.Manager
}

func NewRoute(cfg RouterConfig) *gin.Engine {
	r := gin.Default()
	r.GET("/", Health)
	//用户的一系列操作
	userAccountRepo := user_account.NewUserAccountRepo(cfg.DB)
	//nameFilter 用户布隆过滤器
	nameFilter := user_account.NewRedisBloomFilter(cfg.RDB)
	userAccountService := user_account.NewUserAccountService(userAccountRepo, cfg.JWT, nameFilter)
	if err := userAccountService.WarmUpNameFilter(context.Background()); err != nil {
		log.Printf("预热布隆过滤器失败: %v", err)
	}
	userAccountHandler := user_account.NewUserAccountHandler(userAccountService)
	userAccount := r.Group("/account")
	{
		//公开路由 不需要jwt
		userAccount.GET("/check-username", userAccountHandler.CheckUserName)
		userAccount.POST("/register", userAccountHandler.Register)
		userAccount.POST("/login", userAccountHandler.Login)
		userAccount.POST("/updatepassword", userAccountHandler.UpdatePassword)
		// 受保护路由：需要携带合法且未退出的 JWT
		authed := userAccount.Group("")
		authed.Use(middleware.JWTAuth(cfg.JWT))
		{
			authed.POST("/logout", userAccountHandler.Logout)
			// 接下来写的查看/修改个人信息也直接放这里！
			authed.POST("/updateprofile", userAccountHandler.UpdateProfile)
			authed.GET("/profile", userAccountHandler.GetProfile)
		}
	}

	// 文件上传与访问模块（头像、后续群头像与聊天图片/视频共用）
	imageSvc := upload.NewImageService(cfg.Storage)
	videoSvc := upload.NewVideoService(cfg.Storage, cfg.FFprobePath)
	uploadHandler := upload.NewUploadHandler(imageSvc, videoSvc)

	// 上传接口必须登录鉴权，防止匿名刷接口撑爆磁盘
	uploadGroup := r.Group("/upload")
	uploadGroup.Use(middleware.JWTAuth(cfg.JWT))
	{
		uploadGroup.POST("/image", uploadHandler.UploadImage)
		uploadGroup.POST("/video", uploadHandler.UploadVideo)
	}
	// 文件访问接口保持公开，供前端 <img> / <video> 标签直接加载
	r.GET("/files/*key", uploadHandler.ServeFile)
	//好友的操作
	friendsRepo := friend.NewFriendsRepo(cfg.DB)
	friendsService := friend.NewFriendsService(friendsRepo, userAccountService)
	friendsHandler := friend.NewFriendsHandler(friendsService)
	friendGroup := r.Group("/friend")
	friendGroup.Use(middleware.JWTAuth(cfg.JWT))
	{
		friendGroup.GET("/search", friendsHandler.SearchUsers)
		friendGroup.POST("/request", friendsHandler.SendFriendRequest)
		friendGroup.GET("/requests", friendsHandler.ListReceivedRequests)
		friendGroup.POST("/request/accept", friendsHandler.AcceptFriendRequest)
		friendGroup.POST("/request/reject", friendsHandler.RejectFriendRequest)
		friendGroup.GET("/list", friendsHandler.ListFriends)
		friendGroup.POST("/remark", friendsHandler.UpdateRemark)
		friendGroup.DELETE("/:id", friendsHandler.DeleteFriend)
	}
	// WebSocket 长连接网关
	// 注意：不要挂载 HTTP 的 middleware.JWTAuth，鉴权在 wsHandler.Connect 升级前内部完成
	if cfg.WSManager != nil {
		// 第 3 个参数 onMessage 当前先传 nil，下一步写完私聊消息模块后再传入业务路由器
		wsHandler := gateway.NewHandler(cfg.WSManager, cfg.JWT, nil)
		r.GET("/ws", wsHandler.Connect)
	}
	return r
}
