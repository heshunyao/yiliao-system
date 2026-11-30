package router

import (
	"payment-service/internal/handler"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes(paymentHandler *handler.PaymentHandler) *gin.Engine {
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
		// 支付管理
		payments := api.Group("/payments")
		{
			payments.POST("", paymentHandler.CreatePayment)
			payments.GET("", paymentHandler.GetPaymentByOrderID)
			payments.GET("/list", paymentHandler.ListPayments)
			payments.GET("/stats", paymentHandler.GetPaymentStats)
			payments.GET("/patient/:patientId", paymentHandler.GetPaymentsByPatientID)
			payments.GET("/type/:type", paymentHandler.GetPaymentsByPaymentType)
			payments.GET("/status/:status", paymentHandler.GetPaymentsByStatus)
			payments.POST("/cancel", paymentHandler.CancelPayment)
			payments.POST("/refund", paymentHandler.RefundPayment)
			
			// 支付宝回调
			payments.GET("/alipay/return", paymentHandler.HandleAlipayReturn)
			payments.POST("/alipay/notify", paymentHandler.HandleAlipayNotify)
			
			// 模拟支付
			payments.GET("/mock/pay", paymentHandler.MockPay)
		}
	}
	
	return r
}
