package v1

import (
	"shuyou-go/internal/api/v1/handler"

	"github.com/gin-gonic/gin"
)

var (
	userHandler  = handler.NewUserHandler()
	imageHandler = handler.NewImageHandler()
)

// RegisterPublicRoutes 注册公开路由
func RegisterPublicRoutes(rg *gin.RouterGroup) {
	// 用户相关路由
	user := rg.Group("/user")
	{
		user.POST("/register", userHandler.Register)
		user.POST("/login", userHandler.Login)
	}

	// 图片处理相关路由
	image := rg.Group("/image")
	{
		// 调整图片尺寸，直接返回处理后的图片
		image.POST("/resize", imageHandler.Resize)
	}
}

// RegisterPrivateRoutes 注册需要认证的路由
func RegisterPrivateRoutes(rg *gin.RouterGroup) {
	// 用户相关路由
	user := rg.Group("/user")
	{
		user.GET("/profile", userHandler.GetProfile)
		user.PUT("/profile", userHandler.UpdateProfile)
	}
}
