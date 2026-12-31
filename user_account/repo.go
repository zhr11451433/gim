package user_account

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	// FindByID 用于查个人资料（以及修改前校验）
	FindByID(ctx context.Context, id uint64) (*UserAccount, error)
	// UpdateProfile 更新个人信息
	UpdateProfile(ctx context.Context, id uint64, updates map[string]any) error
	ListAllUserNames(ctx context.Context) ([]string, error)
	// SearchUserByName 按昵称模糊搜索用户，排除 excludeID（通常是当前登录用户自己），按匹配相关度排序
	SearchUserByName(ctx context.Context, keyword string, excludeID uint64, limit int) ([]*UserAccount, error)
	// FindByIDs 查好友申请列表和好友列表
	FindByIDs(ctx context.Context, ids []uint64) ([]*UserAccount, error)
	ExistsByID(ctx context.Context, userID uint64) (bool, error)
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

func (u *UserAccountRepo) FindByID(ctx context.Context, id uint64) (*UserAccount, error) {
	user := &UserAccount{}
	if err := u.db.WithContext(ctx).Where("id = ?", id).First(user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("%w: %v", ErrDataBase, err)
	}
	return user, nil
}

func (u *UserAccountRepo) UpdateProfile(ctx context.Context, id uint64, updates map[string]any) error {
	// 如果没有任何要更新的字段，直接返回成功
	if len(updates) == 0 {
		return nil
	}
	res := u.db.WithContext(ctx).
		Model(&UserAccount{}).
		Where("id = ?", id).
		Updates(updates)
	if res.Error != nil {
		// 并发改名时兜底处理 user_name 唯一索引冲突
		if errors.Is(res.Error, gorm.ErrDuplicatedKey) {
			return ErrUserName
		}
		return fmt.Errorf("%w: %v", ErrDataBase, res.Error)
	}
	return nil
}

func (u *UserAccountRepo) ListAllUserNames(ctx context.Context) ([]string, error) {
	var names []string
	if err := u.db.WithContext(ctx).Model(&UserAccount{}).Pluck("user_name", &names).Error; err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDataBase, err)
	}
	return names, nil
}

// escapeLikeKeyword 转义 SQL LIKE 中的通配符，配合 ESCAPE '!' 使用。
// 说明：
// 1. 你的默认昵称形如 "gim_138..." 带有下划线 '_'，而 SQL 中 '_' 匹配任意单字符、'%' 匹配任意字符串；
// 2. 使用 '!' 作为转义符比 '\' 更稳妥，不用操心 Go 字符串和 MySQL SQL 模式双层反斜杠转义问题；
// 3. 必须先把转义符 '!' 自身转义为 "!!"，再转义 '%' 和 '_'。
func escapeLikeKeyword(keyword string) string {
	replacer := strings.NewReplacer(
		"!", "!!",
		"%", "!%",
		"_", "!_",
	)
	return replacer.Replace(keyword)
}

// SearchUserByName 按昵称模糊搜索用户，并按匹配相关度排序：
// 1. 完全匹配（user_name = '冰糖'）排最前
// 2. 前缀匹配（user_name LIKE '冰糖%'，如 '冰糖雪梨'）排第二
// 3. 中间/后缀包含（user_name LIKE '%冰糖%'，如 '爱吃冰糖'）排第三
// 4. 同档位内按昵称字数从短到长（越短越贴近搜索词），再按 id 升序保证排序稳定
func (u *UserAccountRepo) SearchUserByName(ctx context.Context, keyword string, excludeID uint64, limit int) ([]*UserAccount, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	escaped := escapeLikeKeyword(keyword)
	// 使用 clause.Expr 参数化绑定排序条件，杜绝 SQL 注入
	orderExpr := clause.Expr{
		SQL: `CASE WHEN user_name = ? THEN 0
    		 WHEN user_name LIKE ? ESCAPE '!' THEN 1
			 ELSE 2
        END ASC, CHAR_LENGTH(user_name) ASC,id ASC`,
		Vars: []any{keyword, escaped + "%"},
	}
	var users []*UserAccount
	db := u.db.WithContext(ctx).
		Where("user_name LIKE ? ESCAPE '!'", "%"+escaped+"%")

	// 排除当前登录用户自己（放在 SQL 里排除，保证 LIMIT 返回的条数准确）
	if excludeID > 0 {
		db = db.Where("id <> ?", excludeID)
	}

	if err := db.Order(orderExpr).Limit(limit).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDataBase, err)
	}
	return users, nil
}

func (u *UserAccountRepo) FindByIDs(ctx context.Context, ids []uint64) ([]*UserAccount, error) {
	if len(ids) == 0 {
		return []*UserAccount{}, nil
	}
	var users []*UserAccount
	if err := u.db.WithContext(ctx).Where("id IN (?)", ids).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDataBase, err)
	}
	return users, nil
}

// ExistsByID 判断用户是否存在
func (u *UserAccountRepo) ExistsByID(ctx context.Context, userID uint64) (bool, error) {
	if userID == 0 {
		return false, nil
	}
	var exists int
	err := u.db.WithContext(ctx).
		Model(&UserAccount{}).
		Select("1").
		Where("id = ?", userID).
		Limit(1).
		Take(&exists).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, fmt.Errorf("%w: %v", ErrDataBase, err)
	}
	return true, nil
}
