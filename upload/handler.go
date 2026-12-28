package upload

import (
	"errors"
	"gim/storage"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type UploadHandler struct {
	images *ImageService
	videos *VideoService
}

func NewUploadHandler(images *ImageService, videos *VideoService) *UploadHandler {
	return &UploadHandler{
		images: images,
		videos: videos,
	}
}

// UploadImage 上传图片（受 JWT 保护）：POST /upload/image，表单字段名为 file
func (h *UploadHandler) UploadImage(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取上传文件失败"})
		return
	}
	defer func() {
		_ = file.Close()
	}()

	res, err := h.images.Upload(c.Request.Context(), file, header)
	if err != nil {
		writeUploadError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// UploadVideo 上传视频（受 JWT 保护）：POST /upload/video，表单字段名为 file
func (h *UploadHandler) UploadVideo(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取上传文件失败"})
		return
	}
	defer func() {
		_ = file.Close()
	}()

	res, err := h.videos.Upload(c.Request.Context(), file, header)
	if err != nil {
		writeUploadError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// ServeFile 统一文件访问入口（公开路由，供前端 <img> / <video> 加载）：GET /files/*key
func (h *UploadHandler) ServeFile(c *gin.Context) {
	key := strings.TrimPrefix(c.Param("key"), "/")
	if key == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "文件不存在"})
		return
	}

	var (
		rc          io.ReadCloser
		contentType string
		err         error
	)
	switch {
	case strings.HasPrefix(key, "images/"):
		rc, contentType, err = h.images.Open(c.Request.Context(), key)
	case strings.HasPrefix(key, "videos/"):
		rc, contentType, err = h.videos.Open(c.Request.Context(), key)
	default:
		c.JSON(http.StatusNotFound, gin.H{"error": "文件不存在"})
		return
	}

	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "文件不存在"})
			return
		}
		if errors.Is(err, ErrInvalidFileType) || errors.Is(err, ErrEmptyKey) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "非法文件请求"})
			return
		}
		log.Printf("打开文件失败 key=%q: %v", key, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取文件失败"})
		return
	}
	defer func() {
		_ = rc.Close()
	}()

	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", "inline")
	// 提示：未来如果想让 <video> 完美支持拖动进度条（Range 206），可在这里升级为 http.ServeContent
	if _, err := io.Copy(c.Writer, rc); err != nil {
		return
	}
}

// writeUploadError 统一把上传业务错误映射为 HTTP 状态码
func writeUploadError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrEmptyFile):
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件不能为空"})
	case errors.Is(err, storage.ErrFileTooBig):
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件体积超出限制"})
	case errors.Is(err, ErrInvalidFileType):
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的文件格式"})
	case errors.Is(err, ErrFileMismatch):
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件内容与后缀不匹配"})
	default:
		log.Printf("上传文件失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "文件上传失败"})
	}
}
