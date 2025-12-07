package api

import (
	"shuyou-go/internal/api/middleware"
	"shuyou-go/internal/api/v1"
	"shuyou-go/internal/config"

	"github.com/gin-gonic/gin"
)

// NewRouter 创建路由
func NewRouter(cfg *config.Config) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// 全局中间件
	router.Use(middleware.RequestID())
	router.Use(middleware.Logger())
	router.Use(middleware.Recovery())
	router.Use(middleware.CORS())

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API 路由组
	apiV1 := router.Group("/api/v1")
	{
		// 公开路由（不需要认证）
		public := apiV1.Group("")
		{
			v1.RegisterPublicRoutes(public)
		}

		// 需要认证的路由
		private := apiV1.Group("")
		private.Use(middleware.JWTAuth())
		{
			v1.RegisterPrivateRoutes(private)
		}
	}

	return router
}
