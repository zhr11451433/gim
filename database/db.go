package database

import (
	"gim/config"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var _ Database = (*MySQL)(nil)

// Database 定义接口 依赖接口而不是某个数据库实例
type Database interface {
	InitDB() (*gorm.DB, error)
}

//mysql声明

type MySQL struct {
	dsn          string
	MaxIdleConns int // 最大空闲连接数
	MaxOpenConns int // 最大打开连接数
}

func NewMySQL(cfg *config.MySQLConfig) *MySQL {
	return &MySQL{dsn: cfg.DSN(), MaxIdleConns: cfg.MaxIdleConns, MaxOpenConns: cfg.MaxOpenConns}
}
func (m *MySQL) InitDB() (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(m.dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, err
	}
	// 获取底层 sql.DB，设置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(m.MaxIdleConns) // 最大空闲连接数
	sqlDB.SetMaxOpenConns(m.MaxOpenConns) // 最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Hour)   //MySQL 服务端会自动断开长时间空闲的连接
	return db, nil
}

//其他数据库
