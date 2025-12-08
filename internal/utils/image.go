package utils

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"shuyou-go/pkg/logger"
	"strings"

	"github.com/disintegration/imaging"
	"go.uber.org/zap"
	_ "golang.org/x/image/webp"
)

// ImageFormat 图片格式
type ImageFormat string

const (
	FormatJPEG ImageFormat = "jpeg"
	FormatPNG  ImageFormat = "png"
	FormatGIF  ImageFormat = "gif"
	FormatBMP  ImageFormat = "bmp"
	FormatWebP ImageFormat = "webp"
)

// ResizeMode 缩放模式
type ResizeMode string

const (
	ModeFit    ResizeMode = "fit"    // 保持比例，可能留白
	ModeFill   ResizeMode = "fill"   // 填充，可能裁剪
	ModeResize ResizeMode = "resize" // 拉伸
)

// ImageProcessor 图片处理器
type ImageProcessor struct{}

// NewImageProcessor 创建图片处理器
func NewImageProcessor() *ImageProcessor {
	return &ImageProcessor{}
}

// DecodeImage 解码图片
// 支持格式: JPEG, PNG, GIF, BMP, WebP
func (p *ImageProcessor) DecodeImage(reader io.Reader) (image.Image, ImageFormat, error) {
	// 读取数据到内存，以便多次读取
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, "", fmt.Errorf("读取图片数据失败: %w", err)
	}

	if len(data) == 0 {
		return nil, "", fmt.Errorf("图片数据为空")
	}

	// 检测格式
	detectedFormat := DetectImageFormat(data)
	// 优先使用标准库解码（PNG、JPEG、GIF）
	img, format, err := image.Decode(bytes.NewReader(data))
	if err == nil {
		return img, ImageFormat(format), nil
	} else {
		logger.Error("image Decode", zap.Error(err))
	}

	// 如果标准库失败，尝试使用 imaging 库（支持 BMP 等）
	img, err = imaging.Decode(bytes.NewReader(data))
	if err != nil {
		logger.Error("imaging Decode", zap.Error(err))
		return nil, "", fmt.Errorf("图片解码失败: %w，检测到的格式: %s", err, detectedFormat)
	}

	// imaging 库解码成功，使用检测到的格式
	if detectedFormat != "" {
		return img, detectedFormat, nil
	}

	// 如果无法检测格式，尝试从标准库返回的格式推断
	if format != "" {
		return img, ImageFormat(format), nil
	}

	return img, FormatPNG, nil // 默认返回 PNG
}

// EncodeImage 编码图片
// 支持格式: JPEG, PNG, GIF, BMP
// 注意: WebP 编码不支持，会转换为 PNG
func (p *ImageProcessor) EncodeImage(img image.Image, format ImageFormat, quality int) ([]byte, error) {
	var buf bytes.Buffer
	var err error

	switch format {
	case FormatJPEG:
		if quality <= 0 {
			quality = 90
		}
		err = imaging.Encode(&buf, img, imaging.JPEG, imaging.JPEGQuality(quality))
	case FormatPNG:
		err = imaging.Encode(&buf, img, imaging.PNG)
	case FormatGIF:
		err = imaging.Encode(&buf, img, imaging.GIF)
	case FormatBMP:
		err = imaging.Encode(&buf, img, imaging.BMP)
	case FormatWebP:
		// WebP 编码不支持，转换为 PNG
		err = imaging.Encode(&buf, img, imaging.PNG)
	default:
		// 默认使用 PNG
		err = imaging.Encode(&buf, img, imaging.PNG)
	}

	if err != nil {
		return nil, fmt.Errorf("图片编码失败: %w", err)
	}

	return buf.Bytes(), nil
}

// ResizeImage 调整图片尺寸
// width 和 height 至少有一个要大于 0
// 如果其中一个为 0，则按另一个维度等比例缩放
func (p *ImageProcessor) ResizeImage(img image.Image, width, height int, mode ResizeMode) image.Image {
	// 验证目标尺寸：至少有一个大于 0
	if width <= 0 && height <= 0 {
		return img // 如果两个都是 0 或负数，返回原图
	}
	switch mode {
	case ModeFit:
		// Fit 模式：保持比例，适应目标尺寸（可以放大或缩小）
		return imaging.Fit(img, width, height, imaging.Lanczos)
	case ModeFill:
		// Fill 模式：填充目标尺寸，填充裁剪
		return imaging.Fill(img, width, height, imaging.Center, imaging.Lanczos)
	default:
		// Resize 模式：拉伸到目标尺寸，不保持比例
		return imaging.Resize(img, width, height, imaging.Lanczos)
	}
}

// DetectImageFormat 通过文件头检测图片格式
func DetectImageFormat(data []byte) ImageFormat {
	if len(data) < 4 {
		return ""
	}

	// PNG: 89 50 4E 47 0D 0A 1A 0A
	if len(data) >= 8 && data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47 &&
		data[4] == 0x0D && data[5] == 0x0A && data[6] == 0x1A && data[7] == 0x0A {
		return FormatPNG
	}

	// JPEG: FF D8 FF
	if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return FormatJPEG
	}

	// GIF: 47 49 46 38 (GIF8)
	if len(data) >= 4 && data[0] == 0x47 && data[1] == 0x49 && data[2] == 0x46 && data[3] == 0x38 {
		return FormatGIF
	}

	// BMP: 42 4D (BM)
	if len(data) >= 2 && data[0] == 0x42 && data[1] == 0x4D {
		return FormatBMP
	}

	// WebP: 52 49 46 46 (RIFF) ... 57 45 42 50 (WEBP)
	if len(data) >= 12 && data[0] == 0x52 && data[1] == 0x49 && data[2] == 0x46 && data[3] == 0x46 {
		// 检查是否包含 WEBP 标识
		if len(data) >= 12 && data[8] == 0x57 && data[9] == 0x45 && data[10] == 0x42 && data[11] == 0x50 {
			return FormatWebP
		}
	}

	return ""
}

// GetMIMEType 获取图片的 MIME 类型
func GetMIMEType(format ImageFormat) string {
	switch format {
	case FormatJPEG:
		return "image/jpeg"
	case FormatPNG:
		return "image/png"
	case FormatGIF:
		return "image/gif"
	case FormatBMP:
		return "image/bmp"
	case FormatWebP:
		return "image/webp"
	default:
		return "image/png"
	}
}

// FormatFromExtension 从文件扩展名获取格式
func FormatFromExtension(ext string) ImageFormat {
	ext = strings.ToLower(strings.TrimPrefix(ext, "."))
	switch ext {
	case "jpg", "jpeg":
		return FormatJPEG
	case "png":
		return FormatPNG
	case "gif":
		return FormatGIF
	case "bmp":
		return FormatBMP
	case "webp":
		return FormatWebP
	default:
		return ""
	}
}

// IsSupportedFormat 检查格式是否支持
func IsSupportedFormat(format ImageFormat) bool {
	supported := []ImageFormat{FormatJPEG, FormatPNG, FormatGIF, FormatBMP, FormatWebP}
	for _, f := range supported {
		if f == format {
			return true
		}
	}
	return false
}

// IsSupportedExtension 检查扩展名是否支持
func IsSupportedExtension(ext string) bool {
	format := FormatFromExtension(ext)
	return format != "" && IsSupportedFormat(format)
}

// EncodeToBase64DataURI 将图片编码为 base64 data URI
func (p *ImageProcessor) EncodeToBase64DataURI(img image.Image, format ImageFormat, quality int) (string, error) {
	// WebP 编码不支持，转换为 PNG
	outputFormat := format
	if format == FormatWebP {
		outputFormat = FormatPNG
	}

	encodedData, err := p.EncodeImage(img, outputFormat, quality)
	if err != nil {
		return "", err
	}

	base64Data := base64.StdEncoding.EncodeToString(encodedData)
	mimeType := GetMIMEType(outputFormat)

	return fmt.Sprintf("data:%s;base64,%s", mimeType, base64Data), nil
}

// ProcessImage 处理图片（解码、调整尺寸、编码）
// 这是一个便捷方法，整合了完整的图片处理流程
func (p *ImageProcessor) ProcessImage(reader io.Reader, width, height int, mode ResizeMode, outputFormat ImageFormat, quality int) ([]byte, ImageFormat, error) {
	// 解码
	img, inputFormat, err := p.DecodeImage(reader)
	if err != nil {
		return nil, "", err
	}

	// 调整尺寸
	resizedImg := p.ResizeImage(img, width, height, mode)

	// 确定输出格式
	finalFormat := outputFormat
	if finalFormat == "" {
		// 如果没有指定输出格式，使用输入格式（WebP 除外，转换为 PNG）
		if inputFormat == FormatWebP {
			finalFormat = FormatPNG
		} else {
			finalFormat = inputFormat
		}
	}

	// 编码
	encodedData, err := p.EncodeImage(resizedImg, finalFormat, quality)
	if err != nil {
		return nil, "", err
	}

	return encodedData, finalFormat, nil
}
