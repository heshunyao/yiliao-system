package router

import (
	"visit-service/internal/handler"

	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由
func SetupRouter(visitHandler *handler.VisitHandler) *gin.Engine {
	router := gin.New()
	// 跳过 /health 的访问日志，避免 Consul 健康检查刷屏
	router.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{"/health"}}), gin.Recovery())

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// API路由组
	api := router.Group("/api/v1")
	{
		// 就诊相关接口
		visits := api.Group("/visits")
		{
			visits.POST("", visitHandler.CreateVisit)                                      // 创建就诊记录（挂号）- 使用REST API
			visits.POST("/grpc", visitHandler.CreateVisitGRPC)                             // 创建就诊记录（挂号）- 使用gRPC
			visits.GET("", visitHandler.GetVisitByVisitNo)                                  // 根据就诊号获取就诊信息
			visits.GET("/list", visitHandler.ListVisits)                                   // 列表查询就诊记录
			visits.GET("/stats", visitHandler.GetVisitStats)                               // 就诊统计
			visits.GET("/patient/:patientId", visitHandler.GetVisitsByPatientID)            // 获取患者的就诊记录
			visits.GET("/doctor/:doctorId", visitHandler.GetVisitsByDoctorID)               // 获取医生的就诊记录
			visits.POST("/status", visitHandler.UpdateVisitStatus)                          // 更新就诊状态
			visits.POST("/complete", visitHandler.CompleteVisit)                           // 完成就诊
			visits.POST("/cancel", visitHandler.CancelVisit)                               // 取消就诊
			visits.POST("/payment", visitHandler.UpdatePaymentID)                          // 更新就诊记录的支付ID
		}
	}

	return router
}
