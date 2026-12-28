package user_account

import "time"

type UserAccount struct {
	ID uint64 `gorm:"primaryKey;autoIncrement"`
	//用户昵称
	UserName string `gorm:"type:varchar(32);uniqueIndex;not null"`
	//用户手机号
	PhoneNumber string `gorm:"type:char(11);uniqueIndex;not null"`
	//用户密码 只在登陆使用 注册手机号+验证码
	Password  string    `gorm:"type:varchar(255);not null" json:"-"`
	CreatedAt time.Time `gorm:"autoCreateTime;not null"`
	UpdatedAt time.Time `gorm:"autoUpdateTime;not null"`
	Avatar    string    `gorm:"type:varchar(255);not null;default:''"` // 存头像图片访问 URL
	Signature string    `gorm:"type:varchar(128);not null;default:''"` // 个性签名
	// 性别：0=保密/未知 1=男 2=女
	Sex uint8 `gorm:"type:tinyint unsigned;not null;default:0"`
}
