package dto

// ImageResizeRequest 图片尺寸调整请求
type ImageResizeRequest struct {
	Width  int `json:"width" form:"width" binding:"required,min=1,max=10000"`
	Height int `json:"height" form:"height" binding:"required,min=1,max=10000"`
	// 缩放模式: "fit" (保持比例，可能留白), "fill" (填充，可能裁剪), "stretch" (拉伸)
	Mode string `json:"mode" form:"mode" binding:"omitempty,oneof=fit fill stretch"`
	// 质量 (1-100, 仅对 JPEG 有效)
	Quality int `json:"quality" form:"quality" binding:"omitempty,min=1,max=100"`
}

// ImageResizeResponse 图片尺寸调整响应
type ImageResizeResponse struct {
	ImageData string `json:"base64_json"` // 处理后的图片base64
	Size      int64  `json:"size"`        // 文件大小（字节）
	Format    string `json:"format"`      // 图片格式
}
