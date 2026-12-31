package friend

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrUserNotFound          = errors.New("user not found")
	ErrDataBase              = errors.New("database error")
	ErrRequestAlreadyHandled = errors.New("request already handled")
	ErrNotFriends            = errors.New("not friends")
	ErrRequestNotFound       = errors.New("request not found")
)

type FriendsRepo struct {
	db *gorm.DB
}

func NewFriendsRepo(db *gorm.DB) *FriendsRepo {
	return &FriendsRepo{db: db}
}

type FriendRepository interface {
	SendFriendRequest(ctx context.Context, req *FriendRequest) error
	AcceptFriendRequest(ctx context.Context, requestID, fromUserID, toUserID uint64) error
	FindPendingRequest(ctx context.Context, fromUserID, toUserID uint64) (*FriendRequest, error)
	FindRequestByID(ctx context.Context, requestID uint64) (*FriendRequest, error)
	IsFriend(ctx context.Context, userID, friendID uint64) (bool, error)
	RejectFriendRequest(ctx context.Context, requestID, toUserID uint64) error
	ListFriends(ctx context.Context, userID uint64) ([]*Friend, error)
	DeleteFriend(ctx context.Context, userID, friendID uint64) error
	GetFriend(ctx context.Context, userID, friendID uint64) (*Friend, error)
	UpdateRemark(ctx context.Context, userID, friendID uint64, remark string) error
	ListReceivedRequests(ctx context.Context, UserID uint64) ([]*FriendRequest, error)
}

var _ FriendRepository = (*FriendsRepo)(nil)

// SendFriendRequest 发送好友申请
func (f *FriendsRepo) SendFriendRequest(ctx context.Context, req *FriendRequest) error {
	if err := f.db.WithContext(ctx).Create(req).Error; err != nil {
		return fmt.Errorf("%w: %v", ErrDataBase, err)
	}
	return nil
}

// ListReceivedRequests 查看收到的好友申请
func (f *FriendsRepo) ListReceivedRequests(ctx context.Context, UserID uint64) ([]*FriendRequest, error) {
	var reqs []*FriendRequest
	err := f.db.WithContext(ctx).
		Where("to_user_id = ?", UserID).
		Order("status ASC,updated_at DESC,id DESC").
		Find(&reqs).Error
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDataBase, err)
	}
	return reqs, nil
}

// AcceptFriendRequest 同意添加好友
func (f *FriendsRepo) AcceptFriendRequest(ctx context.Context, requestID, fromUserID, toUserID uint64) error {
	err := f.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 先把申请表状态改为“已同意”（带上 status = pending 防止并发重复点同意）
		res := tx.Model(&FriendRequest{}).
			Where("id = ? and to_user_id = ? and from_user_id = ? and status = ?", requestID, toUserID, fromUserID, RequestStatusPending).
			Updates(map[string]any{"status": RequestStatusAccepted})
		if res.Error != nil {
			return fmt.Errorf("%w: %v", ErrDataBase, res.Error)
		}
		if res.RowsAffected == 0 {
			return ErrRequestAlreadyHandled
		}
		// 2. 构造双向两条好友记录
		friends := []Friend{
			{UserID: fromUserID, FriendID: toUserID},
			{UserID: toUserID, FriendID: fromUserID},
		}
		// 3. 批量插入，配合 OnConflict 忽略唯一索引冲突
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&friends).Error; err != nil {
			return err
		}
		return nil
	})
	return err
}

// RejectFriendRequest 拒绝好友申请
func (f *FriendsRepo) RejectFriendRequest(ctx context.Context, requestID, toUserID uint64) error {
	res := f.db.WithContext(ctx).
		Model(&FriendRequest{}).
		Where("id = ? AND to_user_id = ? AND status = ?", requestID, toUserID, RequestStatusPending).
		Updates(map[string]any{"status": RequestStatusRejected})
	if res.Error != nil {
		return fmt.Errorf("%w: %v", ErrDataBase, res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrRequestAlreadyHandled
	}
	return nil
}

// FindRequestByID 后端通过获取信息而不是信任前端
func (f *FriendsRepo) FindRequestByID(ctx context.Context, requestID uint64) (*FriendRequest, error) {
	var res FriendRequest
	err := f.db.WithContext(ctx).Where("id = ?", requestID).First(&res).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRequestNotFound
		}
		return nil, fmt.Errorf("%w: %v", ErrDataBase, err)
	}
	return &res, nil
}

// FindPendingRequest 查 (me -> target) 有没有待处理申请（防重复发申请）；
// 查 (target -> me) 有没有待处理申请（反向申请——如果对方已经申请过我了、
// 直接走 AcceptFriendRequest 成为好友）
func (f *FriendsRepo) FindPendingRequest(ctx context.Context, fromUserID, toUserID uint64) (*FriendRequest, error) {
	var res FriendRequest
	err := f.db.WithContext(ctx).
		Where("from_user_id = ? AND to_user_id = ? AND status = ?", fromUserID, toUserID, RequestStatusPending).
		First(&res).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRequestNotFound
		}
		return nil, fmt.Errorf("%w: %v", ErrDataBase, err)
	}
	return &res, nil
}

// IsFriend 判断是不是好友
func (f *FriendsRepo) IsFriend(ctx context.Context, userID, friendID uint64) (bool, error) {
	var exists int
	err := f.db.WithContext(ctx).
		Model(&Friend{}).
		Select("1").
		Where("user_id = ? AND friend_id = ?", userID, friendID).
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

// ListFriends 列出好友列表
func (f *FriendsRepo) ListFriends(ctx context.Context, userID uint64) ([]*Friend, error) {
	var friends []*Friend
	err := f.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC,id DESC").
		Find(&friends).Error
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDataBase, err)
	}
	return friends, nil
}

// DeleteFriend 删除好友
func (f *FriendsRepo) DeleteFriend(ctx context.Context, userID, friendID uint64) error {
	err := f.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&Friend{}).
			Where("(user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?)",
				userID, friendID, friendID, userID).
			Delete(&Friend{})
		if res.Error != nil {
			return fmt.Errorf("%w: %v", ErrDataBase, res.Error)
		}
		if res.RowsAffected == 0 {
			return ErrNotFriends
		}
		return nil
	})
	return err
}

// GetFriend 查询单边好友关系（同时用于校验是否是好友 + 获取备注名）
func (f *FriendsRepo) GetFriend(ctx context.Context, userID, friendID uint64) (*Friend, error) {
	var rel Friend
	err := f.db.WithContext(ctx).
		Where("user_id = ? AND friend_id = ?", userID, friendID).
		First(&rel).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFriends
		}
		return nil, fmt.Errorf("%w: %v", ErrDataBase, err)
	}
	return &rel, nil
}

// UpdateRemark 修改我对某个好友的备注名（只改单边，不影响对方给我的备注）
func (f *FriendsRepo) UpdateRemark(ctx context.Context, userID, friendID uint64, remark string) error {
	// 注意：这里用 Update("remark", remark) 而不是 Updates(Friend{Remark: remark})
	// 原因是 GORM 的结构体 Updates 会忽略空字符串 ""，导致用户没法“清空备注”；
	// 指定列名 Update("remark", remark) 才能把备注正常更新为空字符串。
	res := f.db.WithContext(ctx).
		Model(&Friend{}).
		Where("user_id = ? AND friend_id = ?", userID, friendID).
		Update("remark", remark)
	if res.Error != nil {
		return fmt.Errorf("%w: %v", ErrDataBase, res.Error)
	}
	return nil
}
