package handler

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/WYQy1/streamforge/internal/response"
)

const (
	maxImageSize        = 10 << 20 // 图片内容最大 10MB
	maxImageRequestBody = maxImageSize + (1 << 20)
	imageUploadDir      = "uploads/images"
	imagePublicPrefix   = "/uploads/images/"
)

var allowedImageExts = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}

type UploadHandler struct{}

func NewUploadHandler() *UploadHandler {
	return &UploadHandler{}
}

// UploadImage 接收 multipart 字段 file，校验扩展名与真实文件头后原子落盘，
// 返回完整 http(s) URL（与 isValidHTTPURL 规则对齐，可直接写入头像/封面字段）。
func (h *UploadHandler) UploadImage(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImageRequestBody)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid file or exceeds 10MB size limit")
		return
	}
	if !allowedImageExts[strings.ToLower(filepath.Ext(fileHeader.Filename))] {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "only jpg/png/webp images are allowed")
		return
	}

	src, err := fileHeader.Open()
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "cannot open uploaded file")
		return
	}
	defer func() { _ = src.Close() }()

	head := make([]byte, 512)
	n, err := io.ReadFull(src, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		response.ResponseError(c, err)
		return
	}
	// 以真实文件头魔数决定落盘扩展名，不信任客户端文件名后缀。
	realExt := detectImageExt(head[:n])
	if realExt == "" {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid image content: only jpg/png/webp allowed")
		return
	}

	if err := os.MkdirAll(imageUploadDir, 0o755); err != nil {
		response.ResponseError(c, err)
		return
	}
	// 先写临时文件再 Rename，避免客户端中断留下半个可公开访问的图片。
	tmp, err := os.CreateTemp(imageUploadDir, ".tmp-*")
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }() // Rename 成功后 Remove 旧路径为无害空操作

	written, copyErr := io.Copy(tmp, io.LimitReader(io.MultiReader(bytes.NewReader(head[:n]), src), maxImageSize+1))
	closeErr := tmp.Close()
	if copyErr != nil || closeErr != nil {
		response.ResponseError(c, errors.New("failed to save uploaded image"))
		return
	}
	if written == 0 || written > maxImageSize {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "image size must be between 1 byte and 10MB")
		return
	}

	filename := uuid.NewString() + realExt
	if err := os.Rename(tmpPath, filepath.Join(imageUploadDir, filename)); err != nil {
		response.ResponseError(c, err)
		return
	}

	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	host := c.Request.Host
	if host == "" {
		host = "localhost:8080"
	}
	response.Ok(c, http.StatusOK, gin.H{"url": scheme + "://" + host + imagePublicPrefix + filename})
}

// detectImageExt 识别常见图片魔数（Go 标准库 DetectContentType 不支持 WebP，这里自行识别 RIFF/WEBP）。
func detectImageExt(b []byte) string {
	switch {
	case len(b) >= 8 && bytes.Equal(b[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}):
		return ".png"
	case len(b) >= 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		return ".jpg"
	case len(b) >= 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return ".webp"
	default:
		return ""
	}
}
