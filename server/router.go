package server

import (
	"ddd-go/handler"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes(router *gin.Engine, userHandler *handler.UserHandler) {
	// 公开路由
	public := router.Group("/api/v1")
	{
		public.POST("/register", userHandler.Register)
		public.POST("/login", userHandler.Login)
	}

	// 需要认证的路由
	auth := router.Group("/api/v1")
	auth.Use(userHandler.AuthMiddleware())
	{
		auth.GET("/profile", userHandler.GetProfile)
		auth.PUT("/profile", userHandler.UpdateProfile)
		auth.PUT("/password", userHandler.ChangePassword)
	}

	// 管理员路由
	admin := router.Group("/api/v1/admin")
	admin.Use(userHandler.AuthMiddleware(), userHandler.AdminMiddleware())
	{
		admin.GET("/users", userHandler.GetUserList)
		admin.PUT("/users/:id/disable", userHandler.DisableUser)
		admin.PUT("/users/:id/enable", userHandler.EnableUser)
	}
}

