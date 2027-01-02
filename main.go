package main

import (
	"context"
	"errors"
	"fmt"
	"gim/auth"
	"gim/config"
	"gim/database"
	"gim/friend"
	"gim/gateway"
	"gim/route"
	"gim/storage"

	"gim/user_account"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const path = "config/config.yaml"

// models 表示所有的数据表
var models = []any{
	&user_account.UserAccount{},
	&friend.Friend{},
	&friend.FriendRequest{},
}

// AutoMigrate 在主函数里建表
func AutoMigrate(db *gorm.DB) error {
	if db == nil {
		return errors.New("db is nil")
	}
	return db.AutoMigrate(models...)
}

// RunServer web服务优雅关闭
func RunServer(port int, router *gin.Engine, onShutdown func()) error {
	log.Printf("server listening on :%d", port)
	srv := &http.Server{
		Addr:              ":" + strconv.Itoa(port),
		ReadHeaderTimeout: 5 * time.Second,
		Handler:           router,
	}
	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-errCh:
		return fmt.Errorf("listen: %v", err)
	case <-ctx.Done():

		log.Println("shutting down")
		if onShutdown != nil {
			onShutdown()
		}
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %v", err)
	}
	return nil
}

func DBInit(cfg *config.Config) *gorm.DB {
	dbInit := database.NewMySQL(&cfg.MySQL)
	db, err := dbInit.InitDB()
	if err != nil {
		log.Fatalf("初始化 MySQL 失败: %v", err)
	}
	fmt.Println("MySQL 连接成功:", db != nil)
	if err := AutoMigrate(db); err != nil {
		log.Fatalf("自动建表失败: %v", err)
	}
	return db
}

func main() {
	cfg, err := config.Load(path)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	//mysql
	db := DBInit(cfg)
	sqlDB, _ := db.DB()
	defer func() {
		_ = sqlDB.Close()
	}()
	//redis
	rdb, err := database.InitRedis(&cfg.Redis)
	if err != nil {
		log.Fatalf("初始化 Redis 失败: %v", err)
	}
	fmt.Println("Redis 连接成功:", rdb != nil)
	defer func() {
		_ = rdb.Close()
	}()
	blacklist := auth.NewRedisBlacklist(rdb)
	jwt, err := auth.NewJWTManager(cfg, blacklist)
	if err != nil {
		log.Fatalf("初始化JWT失败: %v", err)
	}
	// storage（根据 config.yaml 里的 driver 自动选择 local 或 minio）
	storageCtx, cancelStorage := context.WithTimeout(context.Background(), 10*time.Second)
	st, err := storage.NewStore(storageCtx, &cfg.Storage)
	cancelStorage()
	if err != nil {
		log.Fatalf("初始化 Storage 失败: %v", err)
	}
	fmt.Printf("Storage 初始化成功 (driver=%s)\n", cfg.Storage.Driver)

	// WebSocket 连接池（一阶段内存连接池，后续也可作为 gateway.Pusher 注入好友/消息模块）
	wsManager := gateway.NewManager()
	//web服务启动与关闭
	r := route.NewRoute(route.RouterConfig{
		DB:          db,
		JWT:         jwt,
		RDB:         rdb,
		Storage:     st,
		FFprobePath: cfg.Storage.FFprobePath,
		WSManager:   wsManager,
	})
	err = RunServer(cfg.Server.Port, r, wsManager.CloseAll)
	if err != nil {
		log.Fatal(err)
	}
}
