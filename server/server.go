package server

import (
	"context"
	"ddd-go/config"
	"ddd-go/handler"
	"ddd-go/server/middleware"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Server HTTP服务器
type Server struct {
	config      *config.Config
	logger      *logrus.Logger
	httpServer  *http.Server
	userHandler *handler.UserHandler
}

// NewServer 创建HTTP服务器
func NewServer(cfg *config.Config, log *logrus.Logger, userHandler *handler.UserHandler) *Server {
	// 设置Gin路由
	router := gin.Default()

	// 添加中间件
	router.Use(middleware.LogrusLogger()) // 使用 logrus 日志中间件
	router.Use(gin.Recovery())
	router.Use(middleware.CORSMiddleware())

	// 设置路由
	SetupRoutes(router, userHandler)

	// 创建 HTTP Server
	httpServer := &http.Server{
		Addr:         cfg.Server.Addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		config:      cfg,
		logger:      log,
		httpServer:  httpServer,
		userHandler: userHandler,
	}
}

// Start 启动HTTP服务器（阻塞）
func (s *Server) Start() error {
	s.logger.WithField("addr", s.config.Server.Addr).Info("Server starting...")
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		s.logger.WithError(err).Error("Failed to start server")
		return err
	}
	return nil
}

// Shutdown 优雅关闭服务器
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("Server shutting down gracefully...")
	return s.httpServer.Shutdown(ctx)
}
