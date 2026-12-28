package storage

import (
	"context"
	"errors"
	"fmt"
	"gim/config"
	"io"
	"strings"
)

var (
	ErrFileTooBig = errors.New("file too big")
	ErrNotFound   = errors.New("file not found")
)

// Store 统一文件存储接口（一阶段注入 LocalStore，二阶段无缝切换 MinioStore）
type Store interface {
	Save(ctx context.Context, key string, reader io.Reader) error
	Delete(ctx context.Context, key string) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
}

// MaxBytesReader 限制最多读取 Left 字节，超过上限直接返回 ErrFileTooBig，防止大文件打满磁盘/内存
type MaxBytesReader struct {
	R    io.Reader
	Left int64
}

func (m *MaxBytesReader) Read(p []byte) (int, error) {
	if m.Left < 0 {
		return 0, ErrFileTooBig
	}
	if m.Left == 0 {
		// 已经读到上限了，再多试探 1 字节：
		// 能读出来说明原文件超出限制 -> 报错；返回 EOF 说明刚好卡在上限 -> 合法结束
		var extra [1]byte
		got, err := m.R.Read(extra[:])
		if got > 0 {
			m.Left = -1
			return 0, ErrFileTooBig
		}
		if err != nil {
			return 0, err
		}
		return 0, io.EOF
	}
	if int64(len(p)) > m.Left {
		p = p[:m.Left]
	}
	n, err := m.R.Read(p)
	m.Left -= int64(n)
	return n, err
}

// NewStore 根据配置中的 driver 构造对应的 Store 实现（"local" 或 "minio"）
func NewStore(ctx context.Context, cfg *config.StorageConfig) (Store, error) {
	if cfg == nil {
		return NewLocalStore(""), nil
	}
	switch strings.ToLower(strings.TrimSpace(cfg.Driver)) {
	case "", "local":
		return NewLocalStore(cfg.LocalRoot), nil
	case "minio":
		return NewMinioStore(ctx, &cfg.MinIO)
	default:
		return nil, fmt.Errorf("不支持的存储驱动: %q", cfg.Driver)
	}
}
