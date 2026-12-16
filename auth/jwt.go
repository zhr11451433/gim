package auth

import (
	"context"
	"errors"
	"fmt"
	"gim/config"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTManager struct {
	Secret    []byte
	TTL       time.Duration
	blacklist TokenBlacklist
}

func NewJWTManager(cfg *config.Config, blacklist TokenBlacklist) (*JWTManager, error) {
	if strings.TrimSpace(cfg.JWT.Secret) == "" {
		return nil, errors.New("jwt secret cannot be empty")
	}
	// HS256 建议使用至少 32 字节的随机密钥
	if len([]byte(cfg.JWT.Secret)) < 32 {
		return nil, errors.New("jwt secret must be at least 32 bytes")
	}
	if cfg.JWT.TTL <= 0 {
		return nil, errors.New("jwt expire_hours must be positive")
	}
	return &JWTManager{
		Secret:    []byte(cfg.JWT.Secret),
		TTL:       time.Duration(cfg.JWT.TTL) * time.Hour,
		blacklist: blacklist,
	}, nil
}

// JWTClaims 自定义 JWT Claims
type JWTClaims struct {
	UserID uint64 `json:"user_id"`
	jwt.RegisteredClaims
}

// GenerateToken 生成 JWT
func (m *JWTManager) GenerateToken(userID uint64) (string, error) {
	if m == nil || len(m.Secret) == 0 {
		return "", errors.New("jwt manager is not initialized")
	}

	if userID == 0 {
		return "", errors.New("invalid user id")
	}

	now := time.Now()

	claims := JWTClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.TTL)),
		},
	}

	// 使用 HS256 签名
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(m.Secret)
}

// parseClaims 内部公共验签函数
func (m *JWTManager) parseClaims(tokenStr string) (*JWTClaims, error) {
	if m == nil || len(m.Secret) == 0 {
		return nil, errors.New("jwt manager is not initialized")
	}
	claims := &JWTClaims{}
	token, err := jwt.ParseWithClaims(
		tokenStr,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method == nil || token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, errors.New("unexpected signing method")
			}
			return m.Secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}
	if token == nil || !token.Valid || claims.UserID == 0 {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

// ParseToken 解析并验证 JWT
func (m *JWTManager) ParseToken(ctx context.Context, tokenStr string) (uint64, error) {
	claims, err := m.parseClaims(tokenStr)
	if err != nil {
		return 0, err
	}
	// 如果配置了黑名单，检查该 Token 是否已退出登录
	if m.blacklist != nil {
		blacklisted, err := m.blacklist.IsBlacklisted(ctx, tokenStr)
		if err != nil {
			return 0, fmt.Errorf("check blacklist failed: %w", err)
		}
		if blacklisted {
			return 0, errors.New("token has been logged out")
		}
	}
	return claims.UserID, nil
}

// RevokeToken 退出登录时调用：计算剩余有效期并加入黑名单
func (m *JWTManager) RevokeToken(ctx context.Context, tokenStr string) error {
	if m.blacklist == nil {
		return nil
	}
	claims, err := m.parseClaims(tokenStr)
	if err != nil {
		return err
	}
	remaining := time.Until(claims.ExpiresAt.Time)
	return m.blacklist.Blacklist(ctx, tokenStr, remaining)
}
