package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"shuyou-go/internal/api"
	"shuyou-go/internal/config"
	"shuyou-go/internal/utils"
	"shuyou-go/pkg/logger"

	"go.uber.org/zap"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 初始化日志
	if err := logger.Init(cfg.Log); err != nil {
		log.Fatalf("初始化日志失败: %v", err)
	}
	defer logger.Logger.Sync()

	logger.Info("应用启动", zap.String("app", cfg.App.Name), zap.String("version", cfg.App.Version))

	// 初始化数据库
	db, err := utils.InitDatabase(cfg.Database)
	if err != nil {
		logger.Fatal("初始化数据库失败", zap.Error(err))
	}
	logger.Info("数据库连接成功")

	// 初始化 Redis
	_, err = utils.InitRedis(cfg.Redis)
	if err != nil {
		logger.Fatal("初始化 Redis 失败", zap.Error(err))
	}
	logger.Info("Redis 连接成功")
	defer func() {
		if err := utils.CloseRedis(); err != nil {
			logger.Error("关闭 Redis 连接失败", zap.Error(err))
		}
	}()

	// 初始化路由
	router := api.NewRouter(cfg)

	// 创建 HTTP 服务器
	srv := &http.Server{
		Addr:           fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:        router,
		ReadTimeout:    time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout:   time.Duration(cfg.Server.WriteTimeout) * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	// 启动服务器（在 goroutine 中）
	go func() {
		logger.Info("服务器启动", zap.String("addr", fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("服务器启动失败", zap.Error(err))
		}
	}()

	// 等待中断信号以优雅地关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("正在关闭服务器...")

	// 优雅关闭，等待 5 秒
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("服务器强制关闭", zap.Error(err))
	}

	// 关闭数据库连接
	sqlDB, err := db.DB()
	if err == nil {
		_ = sqlDB.Close()
	}

	// 关闭 Redis 连接
	if err := utils.CloseRedis(); err != nil {
		logger.Error("关闭 Redis 连接失败", zap.Error(err))
	}

	logger.Info("服务器已关闭")
}
