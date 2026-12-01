package router

import (
	"doctor-service/internal/handler"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(doctorHandler *handler.DoctorHandler) *gin.Engine {
	r := gin.New()
	// 跳过 /health 的访问日志，避免 Consul 健康检查刷屏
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
		doctors := api.Group("/doctors")
		{
			doctors.POST("", doctorHandler.CreateDoctor)
			doctors.GET("", doctorHandler.ListDoctors)
			doctors.GET("/department", doctorHandler.GetDoctorsByDepartment)
			doctors.GET("/stats", doctorHandler.GetDoctorStats)
			doctors.GET("/:id", doctorHandler.GetDoctorByID)
			doctors.PUT("/:id", doctorHandler.UpdateDoctor)
			doctors.DELETE("/:id", doctorHandler.DeleteDoctor)
		}

		schedules := api.Group("/schedules")
		{
			schedules.POST("", doctorHandler.CreateSchedule)
			schedules.GET("", doctorHandler.ListSchedules)
			schedules.GET("/doctor", doctorHandler.GetSchedulesByDoctorID)
			schedules.GET("/date", doctorHandler.GetSchedulesByDate)
			schedules.GET("/doctor-date", doctorHandler.GetSchedulesByDoctorAndDate)
			schedules.GET("/:id", doctorHandler.GetScheduleByID)
			schedules.PUT("/:id", doctorHandler.UpdateSchedule)
			schedules.DELETE("/:id", doctorHandler.DeleteSchedule)
		}
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"service": "doctor-service",
		})
	})

	return r
}