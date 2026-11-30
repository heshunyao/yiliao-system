package router

import (
	"prescription-service/internal/handler"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes(prescriptionHandler *handler.PrescriptionHandler) *gin.Engine {
	r := gin.New()
	// 跳过 /health 的访问日志，避免 Consul 健康检查刷屏
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{"/health"}}), gin.Recovery())
	
	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})
	
	// API路由组
	api := r.Group("/api/v1")
	{
		// 药品管理
		drugs := api.Group("/drugs")
		{
			drugs.POST("", prescriptionHandler.CreateDrug)
			drugs.GET("/:id", prescriptionHandler.GetDrugByID)
			drugs.PUT("/:id", prescriptionHandler.UpdateDrug)
			drugs.DELETE("/:id", prescriptionHandler.DeleteDrug)
			drugs.GET("", prescriptionHandler.ListDrugs)
			drugs.GET("/search", prescriptionHandler.SearchDrugs)
		}
		
		// 库存管理
		stocks := api.Group("/stocks")
		{
			stocks.POST("", prescriptionHandler.UpdateStock)
			stocks.GET("", prescriptionHandler.GetStockWithDrug)
			stocks.GET("/low", prescriptionHandler.GetLowStock)
		}
		
		// 处方管理
		prescriptions := api.Group("/prescriptions")
		{
			prescriptions.POST("", prescriptionHandler.CreatePrescription)
			prescriptions.GET("/:id", prescriptionHandler.GetPrescriptionByID)
			prescriptions.GET("/:id/detail", prescriptionHandler.GetPrescriptionDetail)
			prescriptions.GET("", prescriptionHandler.ListPrescriptions)
			prescriptions.GET("/patient/:patientId", prescriptionHandler.GetPrescriptionsByPatientID)
			prescriptions.GET("/doctor/:doctorId", prescriptionHandler.GetPrescriptionsByDoctorID)
			prescriptions.GET("/visit/:visitId", prescriptionHandler.GetPrescriptionByVisitID)
		}
	}
	
	return r
}
