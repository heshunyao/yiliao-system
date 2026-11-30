package router

import (
	"user-service/internal/handler"
	"user-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 注册用户服务路由
func SetupRoutes(r *gin.Engine, userHandler *handler.UserHandler) {
	api := r.Group("/api/v1")
	{
		// 认证接口（公开）
		auth := api.Group("/auth")
		{
			auth.POST("/register", userHandler.Register)
			auth.POST("/login", userHandler.Login)
		}

		// 用户接口（均需登录，权限由网关统一校验）
		users := api.Group("/users")
		users.Use(middleware.Auth())
		{
			users.GET("/profile", userHandler.GetProfile)
			users.PUT("/profile", userHandler.UpdateProfile)
			users.POST("/change-password", userHandler.ChangePassword)

			// 用户管理（管理员）
			users.GET("", userHandler.ListUsers)
			users.GET("/:id", userHandler.GetUserByID)
			users.POST("", userHandler.CreateUser)
			users.PUT("/:id", userHandler.AdminUpdateUser)
			users.PUT("/:id/status", userHandler.UpdateUserStatus)
			users.DELETE("/:id", userHandler.DeleteUser)
		}
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "user-service"})
	})
}
