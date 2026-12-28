package storage

import (
	"context"
	"errors"
	"fmt"
	"gim/config"
	"io"
	"mime"
	"path"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinioStore struct {
	client *minio.Client
	bucket string
}

var _ Store = (*MinioStore)(nil)

func NewMinioStore(ctx context.Context, cfg *config.MinIOConfig) (*MinioStore, error) {
	if cfg == nil {
		return nil, errors.New("minio 配置不能为空")
	}
	if strings.TrimSpace(cfg.Endpoint) == "" || strings.TrimSpace(cfg.Bucket) == "" {
		return nil, errors.New("minio endpoint 和 bucket 不能为空")
	}
	// 2. 构造 AWS S3 V4 签名凭证（AccessKey 类似账号，SecretKey 类似密码，第三个参数是临时 Token 这里传空）
	creds := credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, "")

	// 1. 创建 MinIO 客户端
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  creds,
		Secure: cfg.UseSSL, // true 用 https，false 用 http
	})
	if err != nil {
		return nil, fmt.Errorf("创建 MinIO client 失败: %w", err)
	}

	// 2. 启动时检查 Bucket 是否存在，不存在则自动创建（同时顺带验证 MinIO 连通性）
	exists, err := client.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("检查 bucket %q 失败: %w", cfg.Bucket, err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("创建 bucket %q 失败: %w", cfg.Bucket, err)
		}
	}

	return &MinioStore{
		client: client,
		bucket: cfg.Bucket,
	}, nil
}

func (m *MinioStore) Save(ctx context.Context, key string, reader io.Reader) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("操作取消: %w", err)
	}
	// 2. 去掉开头的斜杠 "/"
	// 原因：对象存储里的 key（如 "images/a.jpg"）通常不带前导斜杠，带了容易产生奇怪的空目录层级
	key = strings.TrimPrefix(key, "/")
	if key == "" {
		return errors.New("对象 key 不能为空")
	}

	// 根据扩展名写入 Content-Type 元数据，方便浏览器直接预览而不是强制下载
	// 3. 根据文件后缀推断 MIME 类型（例如 ".jpg" -> "image/jpeg"）
	// 作用：告诉 MinIO 这是什么文件，以后浏览器访问链接时能直接预览图片/PDF，而不是弹窗强制下载
	contentType := mime.TypeByExtension(path.Ext(key))
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// objectSize 传 -1：表示流式上传未知总大小，SDK 会自动分片读取 reader 直到 EOF
	_, err := m.client.PutObject(ctx, m.bucket, key, reader, -1, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return fmt.Errorf("上传对象 %q 失败: %w", key, err)
	}
	return nil
}

func (m *MinioStore) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("操作取消: %w", err)
	}
	key = strings.TrimPrefix(key, "/")
	if key == "" {
		return nil
	}
	if err := m.client.RemoveObject(ctx, m.bucket, key, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("删除对象 %q 失败: %w", key, err)
	}
	return nil
}

func (m *MinioStore) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("操作取消: %w", err)
	}
	key = strings.TrimPrefix(key, "/")
	if key == "" {
		return nil, ErrNotFound
	}

	obj, err := m.client.GetObject(ctx, m.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("打开对象 %q 失败: %w", key, err)
	}

	// 关键修复：GetObject 是惰性的，调用 Stat() 才会真正校验对象是否存在
	if _, err := obj.Stat(); err != nil {
		_ = obj.Close()
		errResp := minio.ToErrorResponse(err)
		if errResp.Code == "NoSuchKey" || errResp.StatusCode == 404 {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("读取对象元数据 %q 失败: %w", key, err)
	}
	return obj, nil
}
