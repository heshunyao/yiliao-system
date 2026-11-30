package router

import (
	"order-service/internal/handler"

	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由
func SetupRouter(orderHandler *handler.OrderHandler) *gin.Engine {
	r := gin.New()
	// 跳过健康检查的访问日志，避免 Consul 健康检查刷屏
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{"/health", "/api/v1/health"}}), gin.Recovery())
	
	// 添加CORS中间件
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})
	
	// API路由组
	api := r.Group("/api/v1")
	{
		// 订单管理路由
		orders := api.Group("/orders")
		{
			orders.POST("", orderHandler.CreateOrder)                     // 创建订单
			orders.GET("/:id", orderHandler.GetOrderByID)                // 根据ID获取订单
			orders.GET("/detail", orderHandler.GetOrderByOrderNo)        // 根据订单号获取订单
			orders.PUT("/status", orderHandler.UpdateOrderStatus)        // 更新订单状态
			orders.POST("/cancel", orderHandler.CancelOrder)             // 取消订单
			orders.GET("/patient/:patientId", orderHandler.GetOrdersByPatientID) // 根据患者ID获取订单列表
			orders.GET("/type/:type", orderHandler.GetOrdersByOrderType)  // 根据订单类型获取订单列表
			orders.GET("/status/:status", orderHandler.GetOrdersByStatus) // 根据状态获取订单列表
			orders.GET("", orderHandler.ListOrders)                      // 获取订单列表（支持多条件查询）
		}
	}
	
	return r
}
