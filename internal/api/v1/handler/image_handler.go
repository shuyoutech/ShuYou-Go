package handler

import (
	"encoding/base64"
	"fmt"
	"path/filepath"
	"strings"

	"shuyou-go/internal/api/v1/dto"
	"shuyou-go/internal/utils"
	"shuyou-go/pkg/response"

	"github.com/gin-gonic/gin"
)

// ImageHandler 图片处理器
type ImageHandler struct {
	processor *utils.ImageProcessor
}

// NewImageHandler 创建图片处理器
func NewImageHandler() *ImageHandler {
	return &ImageHandler{
		processor: utils.NewImageProcessor(),
	}
}

// Resize 调整图片尺寸
func (h *ImageHandler) Resize(c *gin.Context) {
	// 解析请求参数（包括文件和其他 form 字段）
	var req dto.ImageResizeRequest
	// 使用 ShouldBind 绑定 form 数据（multipart/form-data）
	// 这会同时处理文件和其他 form 字段
	if err := c.ShouldBind(&req); err != nil {
		response.BadRequest(c, fmt.Sprintf("参数错误: %v。请确保提供了 width、height 参数和 image 文件", err))
		return
	}

	// 获取上传的文件
	file, err := c.FormFile("image")
	if err != nil {
		response.BadRequest(c, fmt.Sprintf("请上传图片文件: %v", err))
		return
	}

	// 验证 width 和 height 至少有一个大于 0
	if req.Width <= 0 && req.Height <= 0 {
		response.BadRequest(c, "width 和 height 至少需要指定一个大于 0 的值")
		return
	}

	// 设置默认值
	if req.Mode == "" {
		req.Mode = "resize"
	}
	if req.Quality == 0 {
		req.Quality = 90
	}

	// 验证文件类型
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !utils.IsSupportedExtension(ext) {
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

	// 转换模式
	var resizeMode utils.ResizeMode
	switch req.Mode {
	case "fit":
		resizeMode = utils.ModeFit
	case "fill":
		resizeMode = utils.ModeFill
	default:
		resizeMode = utils.ModeResize
	}

	// 确定输出格式（使用工具类从扩展名获取，如果 WebP 则转换为 PNG）
	outputFormat := utils.FormatFromExtension(ext)
	if outputFormat == utils.FormatWebP {
		outputFormat = utils.FormatPNG // WebP 编码不支持，转换为 PNG
	}

	// 使用工具类处理图片（解码、调整尺寸、编码）
	encodedData, finalFormat, err := h.processor.ProcessImage(src, req.Width, req.Height, resizeMode, outputFormat, req.Quality)
	if err != nil {
		response.BadRequest(c, fmt.Sprintf("图片处理失败: %v", err))
		return
	}

	// 将图片数据转换为 base64 并构建 data URI
	base64Data := base64.StdEncoding.EncodeToString(encodedData)
	mimeType := utils.GetMIMEType(finalFormat)
	dataURI := fmt.Sprintf("data:%s;base64,%s", mimeType, base64Data)

	// 构建响应
	resp := dto.ImageResizeResponse{
		Size:      int64(len(encodedData)),
		Format:    string(finalFormat),
		ImageData: dataURI,
	}

	response.Success(c, resp)
}
