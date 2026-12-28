package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type LocalStore struct {
	root string
}

var _ Store = (*LocalStore)(nil)

func NewLocalStore(root string) *LocalStore {
	if strings.TrimSpace(root) == "" {
		root = "./uploads"
	}
	return &LocalStore{root: root}
}

// ctxReader 给普通 io.Reader 套一层壳，每次 Read 前检查 ctx 是否已取消/超时
type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}

// path 将相对 key（如 images/abc.jpg）安全解析为 root 下的绝对路径，防止路径穿越攻击
func (l *LocalStore) path(key string) (string, error) {
	if l.root == "" {
		return "", errors.New("本地根目录未设置")
	}
	if key == "" || filepath.IsAbs(key) {
		return "", fmt.Errorf("非法 key: %q", key)
	}
	clean := filepath.Clean(key)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("非法 key: %q", key)
	}
	rootAbs, err := filepath.Abs(l.root)
	if err != nil {
		return "", fmt.Errorf("解析根目录失败: %w", err)
	}
	full := filepath.Join(rootAbs, clean)
	rel, err := filepath.Rel(rootAbs, full)
	if err != nil {
		return "", fmt.Errorf("解析路径失败: %w", err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("非法 key: %q", key)
	}
	return full, nil
}

func (l *LocalStore) Save(ctx context.Context, key string, reader io.Reader) (err error) {
	if err = ctx.Err(); err != nil {
		return fmt.Errorf("操作取消: %w", err)
	}
	filePath, err := l.path(key)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}
	// O_CREATE|O_EXCL 保证原子创建新文件，不会意外覆盖同名旧文件
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("文件创建失败: %w", err)
	}
	// 命名返回值 err + defer：只要写入或关闭出错，就自动删掉半截残余文件
	defer func() {
		cerr := file.Close()
		if err != nil {
			_ = os.Remove(filePath)
			return
		}
		if cerr != nil {
			_ = os.Remove(filePath)
			err = fmt.Errorf("文件关闭失败: %w", cerr)
		}
	}()
	if _, err = io.Copy(file, ctxReader{ctx: ctx, r: reader}); err != nil {
		return fmt.Errorf("文件写入失败: %w", err)
	}
	return nil
}

func (l *LocalStore) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("操作取消: %w", err)
	}
	filePath, err := l.path(key)
	if err != nil {
		return err
	}
	info, err := os.Lstat(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("文件删除失败: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("不能删除目录: %q", key)
	}
	if err = os.Remove(filePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("文件删除失败: %w", err)
	}
	return nil
}

func (l *LocalStore) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("操作取消: %w", err)
	}
	if key == "" {
		return nil, ErrNotFound
	}
	filePath, err := l.path(key)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("文件打开失败: %w", err)
	}
	return file, nil
}
