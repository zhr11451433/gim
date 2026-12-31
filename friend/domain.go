package friend

import "time"

// 好友申请状态常量，避免业务代码里写魔法数字
const (
	RequestStatusPending  uint8 = 0 // 待处理
	RequestStatusAccepted uint8 = 1 // 已同意
	RequestStatusRejected uint8 = 2 // 已拒绝
)

// Friend 好友关系表（双向存储：A和B成为好友时，同时插入 A->B 和 B->A 两条记录）
type Friend struct {
	ID       uint64 `gorm:"primaryKey;autoIncrement"`
	UserID   uint64 `gorm:"not null;uniqueIndex:idx_user_friend,priority:1"`
	FriendID uint64 `gorm:"not null;uniqueIndex:idx_user_friend,priority:2"`
	//备注名
	Remark    string    `gorm:"type:varchar(32);not null;default:''"` // 好友备注名（可选）
	CreatedAt time.Time `gorm:"autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"autoUpdateTime;not null"`
}

// FriendRequest 好友申请表
type FriendRequest struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement"`
	FromUserID uint64    `gorm:"not null;index:idx_from_to,priority:1"`
	ToUserID   uint64    `gorm:"not null;index:idx_from_to,priority:2;index:idx_to_status,priority:1"`
	Message    string    `gorm:"type:varchar(128);not null;default:''"` // 申请附言
	Status     uint8     `gorm:"type:tinyint unsigned;not null;default:0;index:idx_to_status,priority:2"`
	CreatedAt  time.Time `gorm:"autoCreateTime;not null"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime;not null"`
}
