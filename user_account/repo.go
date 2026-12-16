package user_account

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound     = errors.New("user not found")
	ErrDataBase         = errors.New("database error")
	ErrUserAlreadyExist = errors.New("user already exist")
)

//仓储层负责底层数据操作 并且不依赖具体数据库

var _ UserAccountRepository = (*UserAccountRepo)(nil)

type UserAccountRepository interface {
	// CreateAccount 创建用户 向用户表中插入数据
	CreateAccount(ctx context.Context, user *UserAccount) error
	// FindByPhone 通过电话号码查找用户
	FindByPhone(ctx context.Context, phone string) (*UserAccount, error)
	// FindByName 通过用户名称查找用户
	FindByName(ctx context.Context, name string) (*UserAccount, error)
	// UpdatePassword 忘记密码 就是用新密码的哈希值覆盖老密码的哈希值 无需删除
	UpdatePassword(ctx context.Context, phone, newPassword string) error
}

type UserAccountRepo struct {
	db *gorm.DB
}

func NewUserAccountRepo(db *gorm.DB) *UserAccountRepo {
	return &UserAccountRepo{db: db}
}

func (u *UserAccountRepo) CreateAccount(ctx context.Context, user *UserAccount) error {
	err := u.db.WithContext(ctx).Create(user).Error
	if err != nil {
		//唯一索引错误
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return ErrUserAlreadyExist
		}
		return fmt.Errorf("%w: %v", ErrDataBase, err)
	}
	return nil
}

func (u *UserAccountRepo) FindByPhone(ctx context.Context, phone string) (*UserAccount, error) {
	user := &UserAccount{}
	if err := u.db.WithContext(ctx).Where("phone_number = ?", phone).First(user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("%w: %v", ErrDataBase, err)
	}
	return user, nil
}

func (u *UserAccountRepo) FindByName(ctx context.Context, name string) (*UserAccount, error) {
	user := &UserAccount{}
	if err := u.db.WithContext(ctx).Where("user_name = ?", name).First(user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("%w: %v", ErrDataBase, err)
	}
	return user, nil
}

func (u *UserAccountRepo) UpdatePassword(ctx context.Context, phone, newPassword string) error {
	res := u.db.WithContext(ctx).
		Model(&UserAccount{}).
		Where("phone_number = ?", phone).
		Update("password", newPassword)
	if res.Error != nil {
		return fmt.Errorf("%w: %v", ErrDataBase, res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}
