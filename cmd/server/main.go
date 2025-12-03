package main

import (
	"context"
	"ddd-go/config"
	"ddd-go/data/cache"
	"ddd-go/data/db"
	"ddd-go/data/impl"
	"ddd-go/handler"
	"ddd-go/server"
	"ddd-go/service"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ddd-go/common/logger"
	"github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

func main() {
	// 1. 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		panic("Failed to load config: " + err.Error())
	}

	// 2. 初始化日志
	log := logger.InitLogger(cfg.Log.Level, cfg.Log.Format)
	log.WithFields(map[string]interface{}{
		"env":    cfg.Env,
		"level":  cfg.Log.Level,
		"format": cfg.Log.Format,
	}).Info("Logger initialized")

	// 3. 初始化数据库连接
	dsn := cfg.MySQL.DSN()
	gormDB, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: newGormLogger(log),
	})
	if err != nil {
		log.WithError(err).Fatal("Failed to connect to database")
		return
	}
	log.Info("Database connected successfully")

	// 4. 自动迁移（仅开发环境）
	if cfg.Env == "development" {
		if err := gormDB.AutoMigrate(&db.UserModel{}); err != nil {
			log.WithError(err).Warn("Failed to auto migrate")
		} else {
			log.Info("Database migration completed")
		}
	}

	// 5. 初始化Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	log.Info("Redis client initialized")

	// 6. 初始化缓存
	userCache := cache.NewUserCache(redisClient)

	// 7. 初始化仓库实现
	userRepo := impl.NewUserRepository(gormDB, userCache)

	// 8. 初始化业务服务
	userService := service.NewUserService(userRepo, log)

	// 9. 初始化HTTP处理器
	userHandler := handler.NewUserHandler(userService, cfg.JWT.Secret)

	// 10. 创建HTTP服务器
	srv := server.NewServer(cfg, log, userHandler)

	// 11. 在 goroutine 中启动服务器
	go func() {
		if err := srv.Start(); err != nil {
			log.WithError(err).Error("Server failed to start")
		}
	}()

	// 12. 等待中断信号以优雅关闭服务器
	quit := make(chan os.Signal, 1)
	// 监听 SIGINT 和 SIGTERM 信号
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// 13. 创建带超时的 context，用于优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 14. 优雅关闭 HTTP 服务器
	if err := srv.Shutdown(ctx); err != nil {
		log.WithError(err).Error("Server forced to shutdown")
	}

	// 15. 关闭数据库连接
	sqlDB, err := gormDB.DB()
	if err == nil {
		if err := sqlDB.Close(); err != nil {
			log.WithError(err).Error("Failed to close database connection")
		} else {
			log.Info("Database connection closed")
		}
	}

	// 16. 关闭 Redis 连接
	if err := redisClient.Close(); err != nil {
		log.WithError(err).Error("Failed to close Redis connection")
	} else {
		log.Info("Redis connection closed")
	}

	log.Info("Server exited")
}

// newGormLogger 自定义GORM Logger，使用 logrus
func newGormLogger(log *logrus.Logger) gormLogger.Interface {
	// 根据环境设置日志级别
	logLevel := gormLogger.Silent
	if log.Level == logrus.DebugLevel {
		logLevel = gormLogger.Info
	} else if log.Level == logrus.InfoLevel {
		logLevel = gormLogger.Warn
	}
	return gormLogger.Default.LogMode(logLevel)
}
