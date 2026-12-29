package friend

import "gorm.io/gorm"

type FriendsRepo struct {
	db *gorm.DB
}

func NewFriendsRepo(db *gorm.DB) *FriendsRepo {
	return &FriendsRepo{db: db}
}
