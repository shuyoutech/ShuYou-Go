package handler

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"path/filepath"
	"strings"

	"shuyou-go/internal/api/v1/dto"
	"shuyou-go/pkg/response"

	"github.com/disintegration/imaging"
	"github.com/gin-gonic/gin"
)

// ImageHandler 图片处理器
type ImageHandler struct{}

// NewImageHandler 创建图片处理器
func NewImageHandler() *ImageHandler {
	return &ImageHandler{}
}

// Resize 调整图片尺寸
func (h *ImageHandler) Resize(c *gin.Context) {
	// 解析请求参数
	var req dto.ImageResizeRequest
	if err := c.ShouldBind(&req); err != nil {
		response.BadRequest(c, fmt.Sprintf("参数错误: %v", err))
		return
	}

	// 设置默认值
	if req.Mode == "" {
		req.Mode = "fit"
	}
	if req.Quality == 0 {
		req.Quality = 90
	}

	// 获取上传的文件
	file, err := c.FormFile("image")
	if err != nil {
		response.BadRequest(c, "请上传图片文件")
		return
	}

	// 验证文件类型
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExtArr := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp"}
	isAllowed := false
	for _, allowedExt := range allowedExtArr {
		if ext == allowedExt {
			isAllowed = true
			break
		}
	}
	if !isAllowed {
		response.BadRequest(c, "不支持的图片格式，支持: jpg, jpeg, png, gif, bmp, webp")
		return
	}

	// 打开文件
	src, err := file.Open()
	if err != nil {
		response.InternalServerError(c, fmt.Sprintf("打开文件失败: %v", err))
		return
	}
	defer src.Close()

	// 解码图片
	img, format, err := image.Decode(src)
	if err != nil {
		response.BadRequest(c, fmt.Sprintf("图片解码失败: %v", err))
		return
	}

	// 根据模式调整尺寸
	var resizedImg image.Image
	switch req.Mode {
	case "fit":
		resizedImg = imaging.Fit(img, req.Width, req.Height, imaging.Lanczos)
	case "fill":
		resizedImg = imaging.Fill(img, req.Width, req.Height, imaging.Center, imaging.Lanczos)
	case "stretch":
		resizedImg = imaging.Resize(img, req.Width, req.Height, imaging.Lanczos)
	default:
		resizedImg = imaging.Fit(img, req.Width, req.Height, imaging.Lanczos)
	}

	// 编码图片
	var encodedData []byte
	var finalFormat string
	if format == "jpeg" || format == "jpg" {
		encodedData, err = encodeJPEG(resizedImg, req.Quality)
		finalFormat = "jpeg"
	} else {
		encodedData, err = encodeImage(resizedImg, format)
		finalFormat = format
	}
	if err != nil {
		response.InternalServerError(c, fmt.Sprintf("图片编码失败: %v", err))
		return
	}

	// 构建响应
	resp := dto.ImageResizeResponse{
		Size:   int64(len(encodedData)),
		Format: finalFormat,
	}
	// 将图片数据转换为 base64
	resp.ImageData = base64.StdEncoding.EncodeToString(encodedData)

	response.Success(c, resp)
}

// encodeJPEG 编码 JPEG 图片
func encodeJPEG(img image.Image, quality int) ([]byte, error) {
	var buf bytes.Buffer
	err := imaging.Encode(&buf, img, imaging.JPEG, imaging.JPEGQuality(quality))
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// encodeImage 编码其他格式图片
func encodeImage(img image.Image, format string) ([]byte, error) {
	var buf bytes.Buffer
	var err error

	switch format {
	case "png":
		err = imaging.Encode(&buf, img, imaging.PNG)
	case "gif":
		err = imaging.Encode(&buf, img, imaging.GIF)
	case "bmp":
		err = imaging.Encode(&buf, img, imaging.BMP)
	default:
		// 默认使用 PNG
		err = imaging.Encode(&buf, img, imaging.PNG)
	}

	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
