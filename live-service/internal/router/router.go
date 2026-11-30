package router

import (
	"live-service/internal/handler"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupRoutes 注册直播服务路由
func SetupRoutes(liveHandler *handler.LiveHandler) *gin.Engine {
	r := gin.New()
	// 跳过 /health 的访问日志，避免健康检查刷屏
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{"/health"}}), gin.Recovery())

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	api := r.Group("/api/v1")
	{
		lives := api.Group("/lives")
		{
			lives.GET("", liveHandler.ListRooms)
			lives.GET("/stats", liveHandler.GetStats)
			lives.GET("/:id", liveHandler.GetRoom)
			lives.GET("/:id/play", liveHandler.GetPlayInfo)
			lives.POST("", liveHandler.CreateRoom)
			lives.PUT("/:id", liveHandler.UpdateRoom)
			lives.POST("/:id/start", liveHandler.StartRoom)
			lives.POST("/:id/stop", liveHandler.StopRoom)
			lives.DELETE("/:id", liveHandler.DeleteRoom)
		}
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "live-service",
		})
	})

	return r
}
