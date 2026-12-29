package friend

import (
	"context"
	"gim/user_account"
)

// UserReader 此接口由user_account.UserAccountService实现
type UserReader interface {
	GetProfile(ctx context.Context, userID uint64) (*user_account.ProfileResp, error)
	GetUsersByIDs(ctx context.Context, ids []uint64) (map[uint64]*user_account.ProfileResp, error)
	SearchUsers(ctx context.Context, currentUserID uint64, keyword string, limit int) ([]*user_account.ProfileResp, error)
}

var _ UserReader = (*user_account.UserAccountService)(nil)

type FriendsService struct {
	repo       *FriendsRepo
	userReader UserReader
}

func NewFriendsService(repo *FriendsRepo, userRepo UserReader) *FriendsService {
	return &FriendsService{repo: repo, userReader: userRepo}
}
