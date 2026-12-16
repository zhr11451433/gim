package auth

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

//退出登陆

const blacklistPrefix = "jwt:blacklist:"

// TokenBlacklist 抽象黑名单接口（遵守依赖倒置，以后想换内存或其他存储无需改 JWTManager）
type TokenBlacklist interface {
	Blacklist(ctx context.Context, token string, ttl time.Duration) error
	IsBlacklisted(ctx context.Context, token string) (bool, error)
}

var _ TokenBlacklist = (*RedisBlacklist)(nil)

type RedisBlacklist struct {
	rdb *redis.Client
}

func NewRedisBlacklist(rdb *redis.Client) *RedisBlacklist {
	return &RedisBlacklist{rdb: rdb}
}

// Blacklist 将退出的 token 写入 Redis，并设置剩余有效时间为过期时间
func (b *RedisBlacklist) Blacklist(ctx context.Context, token string, ttl time.Duration) error {
	// 防坑点：在 Redis 中如果 ttl <= 0 会变成“永不过期”！
	// ttl <= 0 说明 token 本身已经过期了，无需再写入黑名单
	if ttl <= 0 {
		return nil
	}
	key := blacklistPrefix + token
	return b.rdb.Set(ctx, key, "1", ttl).Err()
}

// IsBlacklisted 检查 token 是否在黑名单里
func (b *RedisBlacklist) IsBlacklisted(ctx context.Context, token string) (bool, error) {
	key := blacklistPrefix + token
	count, err := b.rdb.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
