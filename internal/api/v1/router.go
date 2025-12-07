package v1

import (
	"shuyou-go/internal/api/v1/handler"

	"github.com/gin-gonic/gin"
)

var (
	userHandler = handler.NewUserHandler()
)

// RegisterPublicRoutes 注册公开路由
func RegisterPublicRoutes(rg *gin.RouterGroup) {
	// 用户相关路由
	user := rg.Group("/user")
	{
		user.POST("/register", userHandler.Register)
		user.POST("/login", userHandler.Login)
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
