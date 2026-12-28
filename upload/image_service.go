package upload

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"gim/storage"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"strings"

	"fmt"
)

var (
	ErrEmptyFile       = errors.New("empty file")
	ErrInvalidFileType = errors.New("file type not allowed")
	ErrFileMismatch    = errors.New("file content does not match extension")
	ErrEmptyKey        = errors.New("empty key")
)

const (
	maxImageSize  int64 = 5 << 20 // 单张图片上限 5MB
	FileURLPrefix       = "/files/"
)

// allowedImageExt 允许的图片后缀 -> 真实 MIME 类型映射
var allowedImageExt = map[string]string{
	".jpg":  "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
	".jpeg": "image/jpeg",
}

// UploadResult 图片和视频上传共用的返回结果
type UploadResult struct {
	Key         string `json:"key"`
	URL         string `json:"url"`
	ContentType string `json:"content_type"`
}

type ImageService struct {
	storage storage.Store
}

func NewImageService(storage storage.Store) *ImageService {
	return &ImageService{storage: storage}
}

func (s *ImageService) Upload(ctx context.Context, file multipart.File, header *multipart.FileHeader) (*UploadResult, error) {
	if s.storage == nil {
		return nil, errors.New("storage is nil")
	}
	if file == nil || header == nil {
		return nil, ErrEmptyFile
	}
	if header.Size <= 0 {
		return nil, ErrEmptyFile
	}
	if header.Size > maxImageSize {
		return nil, storage.ErrFileTooBig
	}

	// 1. 校验后缀是否在白名单内
	ext := strings.ToLower(path.Ext(header.Filename))
	expectedType, ok := allowedImageExt[ext]
	if !ok {
		return nil, ErrInvalidFileType
	}

	// 2. 读取文件前 512 字节做魔数（Magic Number）检测，防止把恶意文件改后缀伪装成图片
	headerBytes := make([]byte, 512)
	n, err := io.ReadFull(file, headerBytes)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, err
	}
	if n == 0 {
		return nil, ErrEmptyFile
	}
	contentType := http.DetectContentType(headerBytes[:n])
	if contentType != expectedType {
		return nil, ErrFileMismatch
	}

	// 3. 关键：把文件读取指针重置回开头！否则保存的图片会缺掉前 512 字节导致损坏
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	// 4. 生成随机不可预测的存储 key（如 images/a65f9647...jpg）
	key, err := newImageKey(ext)
	if err != nil {
		return nil, err
	}

	// 5. 套上 MaxBytesReader 流式保存（双重防线：防止 header.Size 被伪造）
	if err = s.storage.Save(ctx, key, &storage.MaxBytesReader{R: file, Left: maxImageSize}); err != nil {
		return nil, fmt.Errorf("failed to save image: %w", err)
	}

	return &UploadResult{
		Key:         key,
		URL:         FileURLPrefix + key,
		ContentType: contentType,
	}, nil
}

func newImageKey(ext string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate image key: %w", err)
	}
	return "images/" + hex.EncodeToString(buf) + ext, nil
}

func (s *ImageService) Delete(ctx context.Context, key string) error {
	if s.storage == nil {
		return errors.New("storage is nil")
	}
	if key == "" {
		return ErrEmptyKey
	}
	return s.storage.Delete(ctx, key)
}

// Open 校验后缀白名单后打开图片流，并返回对应的 Content-Type
func (s *ImageService) Open(ctx context.Context, key string) (io.ReadCloser, string, error) {
	if s.storage == nil {
		return nil, "", errors.New("storage is nil")
	}
	if key == "" {
		return nil, "", ErrEmptyKey
	}
	ext := strings.ToLower(path.Ext(key))
	contentType, ok := allowedImageExt[ext]
	if !ok {
		return nil, "", ErrInvalidFileType
	}
	rc, err := s.storage.Open(ctx, key)
	if err != nil {
		return nil, "", err
	}
	return rc, contentType, nil
}
