package upload

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"gim/storage"
	"io"
	"mime/multipart"
	"os"
	"os/exec"
	"path"
	"strings"
	"time"
)

const (
	maxVideoSize int64 = 15 << 20 // 单个视频上限 15MB
	probeTimeout       = 8 * time.Second
)

// allowedVideoExt 允许的视频后缀 -> MIME 类型映射
var allowedVideoExt = map[string]string{
	".mp4":  "video/mp4",
	".webm": "video/webm",
	".mov":  "video/quicktime",
	".avi":  "video/x-msvideo",
	".mkv":  "video/x-matroska",
}

type VideoService struct {
	storage     storage.Store
	ffprobePath string
}

func NewVideoService(st storage.Store, ffprobePath string) *VideoService {
	return &VideoService{
		storage:     st,
		ffprobePath: strings.TrimSpace(ffprobePath),
	}
}

func (v *VideoService) Upload(ctx context.Context, file multipart.File, header *multipart.FileHeader) (*UploadResult, error) {
	if v.storage == nil {
		return nil, errors.New("storage is nil")
	}
	if file == nil || header == nil {
		return nil, ErrEmptyFile
	}
	if header.Size <= 0 {
		return nil, ErrEmptyFile
	}
	if header.Size > maxVideoSize {
		return nil, storage.ErrFileTooBig
	}

	// 1. 校验视频后缀白名单
	ext := strings.ToLower(path.Ext(header.Filename))
	contentType, ok := allowedVideoExt[ext]
	if !ok {
		return nil, ErrInvalidFileType
	}

	// 2. 用 ffprobe 探测文件真实容器格式以及是否包含视频轨道
	if err := v.probeAllowedVideo(ctx, file, ext); err != nil {
		return nil, err
	}

	// 3. 生成随机存储 key（如 videos/b06fd840...mp4）
	key, err := newVideoKey(ext)
	if err != nil {
		return nil, err
	}

	// 4. 套上 MaxBytesReader 流式保存
	if err = v.storage.Save(ctx, key, &storage.MaxBytesReader{R: file, Left: maxVideoSize}); err != nil {
		return nil, fmt.Errorf("failed to save video: %w", err)
	}

	return &UploadResult{
		Key:         key,
		URL:         FileURLPrefix + key,
		ContentType: contentType,
	}, nil
}

func newVideoKey(ext string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate video key: %w", err)
	}
	return "videos/" + hex.EncodeToString(buf) + ext, nil
}

func (v *VideoService) Delete(ctx context.Context, key string) error {
	if v.storage == nil {
		return errors.New("storage is nil")
	}
	if key == "" {
		return ErrEmptyKey
	}
	return v.storage.Delete(ctx, key)
}

func (v *VideoService) Open(ctx context.Context, key string) (io.ReadCloser, string, error) {
	if v.storage == nil {
		return nil, "", errors.New("storage is nil")
	}
	if key == "" {
		return nil, "", ErrEmptyKey
	}
	ext := strings.ToLower(path.Ext(key))
	contentType, ok := allowedVideoExt[ext]
	if !ok {
		return nil, "", ErrInvalidFileType
	}
	rc, err := v.storage.Open(ctx, key)
	if err != nil {
		return nil, "", err
	}
	return rc, contentType, nil
}

// probeResult 接收 ffprobe 输出的 JSON 探测结果
type probeResult struct {
	Streams []struct {
		CodecType string `json:"codec_type"` // 例如 video、audio
	} `json:"streams"`
	Format struct {
		FormatName string `json:"format_name"` // 例如 mov,mp4,m4a,3gp,3g2,mj2
	} `json:"format"`
}

// probeAllowedVideo 用 ffprobe 判断文件是否为 ext 对应的真实视频，结束后恢复文件读取指针到开头
func (v *VideoService) probeAllowedVideo(ctx context.Context, file io.ReadSeeker, ext string) error {
	if _, ok := allowedVideoExt[ext]; !ok {
		return ErrInvalidFileType
	}
	bin, err := v.resolveFFprobeBin()
	if err != nil {
		return err
	}

	// 落临时文件供 ffprobe 随机 Seek 读取（如读取 MP4 末尾的 moov 元数据），结束后自动删除
	tmp, err := os.CreateTemp("", "video-probe-*.bin")
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %w", err)
	}
	tmpPath := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}()

	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if _, err = io.Copy(tmp, &storage.MaxBytesReader{R: file, Left: maxVideoSize}); err != nil {
		return err
	}
	// Windows 下必须先 Close 释放文件句柄，再交给外部进程 ffprobe 读取，否则可能占用报错
	if err = tmp.Close(); err != nil {
		return err
	}
	// 测完记得把原上传文件指针倒回开头，供后续 Storage.Save 使用
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return err
	}

	probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()

	formatName, hasVideo, err := runFFprobe(probeCtx, bin, tmpPath)
	if err != nil {
		return err
	}
	if !hasVideo || !videoFormatMatches(ext, formatName) {
		return ErrFileMismatch
	}
	return nil
}

// resolveFFprobeBin 优先使用配置中的路径，未配置时从系统环境变量 PATH 中查找
func (v *VideoService) resolveFFprobeBin() (string, error) {
	if v.ffprobePath != "" {
		if _, err := os.Stat(v.ffprobePath); err != nil {
			return "", fmt.Errorf("配置的 ffprobe 路径无效: %w", err)
		}
		return v.ffprobePath, nil
	}
	bin, err := exec.LookPath("ffprobe")
	if err != nil {
		return "", errors.New("未找到 ffprobe，请将其加入系统 PATH 或在 config.yaml 配置 storage.ffprobe_path")
	}
	return bin, nil
}

func runFFprobe(ctx context.Context, bin, filePath string) (string, bool, error) {
	cmd := exec.CommandContext(ctx, bin,
		"-v", "error",
		"-probesize", "5000000",
		"-analyzeduration", "5000000",
		"-select_streams", "v:0",
		"-show_entries", "stream=codec_type:format=format_name",
		"-of", "json",
		filePath,
	)
	cmd.Stdin = nil
	cmd.WaitDelay = 2 * time.Second

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &limitedBuffer{buf: &stdout, limit: 64 << 10} // 最多收 64KB，防输出撑爆内存
	cmd.Stderr = &limitedBuffer{buf: &stderr, limit: 8 << 10}  // 最多收 8KB

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", false, fmt.Errorf("ffprobe 超时: %w", ctx.Err())
		}
		return "", false, fmt.Errorf("ffprobe 检测失败: %w", err)
	}

	var result probeResult
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		return "", false, fmt.Errorf("解析 ffprobe 结果失败: %w", err)
	}

	hasVideo := false
	for _, stream := range result.Streams {
		if stream.CodecType == "video" {
			hasVideo = true
			break
		}
	}
	return result.Format.FormatName, hasVideo, nil
}

func videoFormatMatches(ext, formatName string) bool {
	found := make(map[string]struct{})
	for part := range strings.SplitSeq(formatName, ",") {
		found[strings.TrimSpace(part)] = struct{}{}
	}
	switch ext {
	case ".mp4", ".mov":
		_, mp4 := found["mp4"]
		_, mov := found["mov"]
		return mp4 || mov
	case ".webm":
		_, ok := found["webm"]
		return ok
	case ".mkv":
		_, ok := found["matroska"]
		return ok
	case ".avi":
		_, ok := found["avi"]
		return ok
	default:
		return false
	}
}

// limitedBuffer 限制写入内存缓冲区的最大字节数，超出部分静默丢弃而不报错
type limitedBuffer struct {
	buf   *bytes.Buffer
	limit int
}

func (w *limitedBuffer) Write(p []byte) (int, error) {
	remain := w.limit - w.buf.Len()
	if remain <= 0 {
		return len(p), nil
	}
	if len(p) > remain {
		p = p[:remain]
	}
	_, err := w.buf.Write(p)
	return len(p), err
}
