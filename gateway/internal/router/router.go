package router

import (
	"net/http"

	"gateway/internal/middleware"
	"gateway/internal/proxy"
	"gateway/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// 下游服务名，与 config.yml 中 services.*.name 保持一致
const (
	svcUser         = "user-service"
	svcDoctor       = "doctor-service"
	svcDepartment   = "department-service"
	svcPrescription = "prescription-service"
	svcPayment      = "payment-service"
	svcOrder        = "order-service"
	svcVisit        = "visit-service"
	svcLive         = "live-service"
)

// SetupRoutes 注册网关全部路由
func SetupRoutes(r *gin.Engine, serviceProxy *proxy.ServiceProxy, logger *logrus.Logger, jwtSecret string) {
	jwtAuth := middleware.JWTAuth(jwtSecret)
	optionalAuth := middleware.OptionalJWTAuth(jwtSecret)
	adminOnly := middleware.RequireRole(middleware.RoleAdmin)
	doctorOrAdmin := middleware.RequireRole(middleware.RoleDoctor, middleware.RoleAdmin)

	v1 := r.Group("/api/v1")

	// ==================== 认证（公开） ====================
	auth := v1.Group("/auth")
	{
		auth.POST("/login", serviceProxy.ProxyTo(svcUser))
		auth.POST("/register", serviceProxy.ProxyTo(svcUser))
	}

	// ==================== 用户（登录用户） ====================
	users := v1.Group("/users")
	users.Use(jwtAuth)
	{
		users.GET("/profile", serviceProxy.ProxyTo(svcUser))
		users.PUT("/profile", serviceProxy.ProxyTo(svcUser))
		users.POST("/change-password", serviceProxy.ProxyTo(svcUser))
	}

	// ==================== 用户管理（管理员） ====================
	userAdmin := v1.Group("/users")
	userAdmin.Use(jwtAuth, adminOnly)
	{
		userAdmin.GET("", serviceProxy.ProxyTo(svcUser))
		userAdmin.POST("", serviceProxy.ProxyTo(svcUser))
		userAdmin.GET("/:id", serviceProxy.ProxyTo(svcUser))
		userAdmin.PUT("/:id", serviceProxy.ProxyTo(svcUser))
		userAdmin.PUT("/:id/status", serviceProxy.ProxyTo(svcUser))
		userAdmin.DELETE("/:id", serviceProxy.ProxyTo(svcUser))
	}

	// ==================== 科室 ====================
	departments := v1.Group("/departments")
	departments.Use(optionalAuth)
	{
		departments.GET("", serviceProxy.ProxyTo(svcDepartment))
		departments.GET("/:id", serviceProxy.ProxyTo(svcDepartment))
		departments.GET("/:id/doctors", serviceProxy.ProxyTo(svcDepartment))
	}

	departmentAdmin := v1.Group("/departments")
	departmentAdmin.Use(jwtAuth, adminOnly)
	{
		departmentAdmin.POST("", serviceProxy.ProxyTo(svcDepartment))
		departmentAdmin.PUT("/:id", serviceProxy.ProxyTo(svcDepartment))
		departmentAdmin.DELETE("/:id", serviceProxy.ProxyTo(svcDepartment))
	}

	// ==================== 医生 ====================
	doctors := v1.Group("/doctors")
	doctors.Use(optionalAuth)
	{
		doctors.GET("", serviceProxy.ProxyTo(svcDoctor))
		doctors.GET("/department", serviceProxy.ProxyTo(svcDoctor))
		doctors.GET("/stats", serviceProxy.ProxyTo(svcDoctor))
		doctors.GET("/:id", serviceProxy.ProxyTo(svcDoctor))
	}

	doctorAdmin := v1.Group("/doctors")
	doctorAdmin.Use(jwtAuth, doctorOrAdmin)
	{
		doctorAdmin.POST("", serviceProxy.ProxyTo(svcDoctor))
		doctorAdmin.PUT("/:id", serviceProxy.ProxyTo(svcDoctor))
		doctorAdmin.DELETE("/:id", serviceProxy.ProxyTo(svcDoctor))
	}

	// ==================== 排班 ====================
	schedules := v1.Group("/schedules")
	schedules.Use(jwtAuth)
	{
		schedules.GET("", serviceProxy.ProxyTo(svcDoctor))
		schedules.GET("/doctor", serviceProxy.ProxyTo(svcDoctor))
		schedules.GET("/date", serviceProxy.ProxyTo(svcDoctor))
		schedules.GET("/doctor-date", serviceProxy.ProxyTo(svcDoctor))
		schedules.GET("/:id", serviceProxy.ProxyTo(svcDoctor))
	}

	scheduleAdmin := v1.Group("/schedules")
	scheduleAdmin.Use(jwtAuth, doctorOrAdmin)
	{
		scheduleAdmin.POST("", serviceProxy.ProxyTo(svcDoctor))
		scheduleAdmin.PUT("/:id", serviceProxy.ProxyTo(svcDoctor))
		scheduleAdmin.DELETE("/:id", serviceProxy.ProxyTo(svcDoctor))
	}

	// ==================== 就诊 ====================
	visits := v1.Group("/visits")
	visits.Use(jwtAuth)
	{
		visits.POST("", serviceProxy.ProxyTo(svcVisit))
		visits.GET("", serviceProxy.ProxyTo(svcVisit))
		visits.GET("/list", serviceProxy.ProxyTo(svcVisit))
		visits.GET("/stats", serviceProxy.ProxyTo(svcVisit))
		visits.GET("/patient/:patientId", serviceProxy.ProxyTo(svcVisit))
		visits.GET("/doctor/:doctorId", serviceProxy.ProxyTo(svcVisit))
	}

	visitAdmin := v1.Group("/visits")
	visitAdmin.Use(jwtAuth, doctorOrAdmin)
	{
		visitAdmin.POST("/status", serviceProxy.ProxyTo(svcVisit))
		visitAdmin.POST("/complete", serviceProxy.ProxyTo(svcVisit))
		visitAdmin.POST("/cancel", serviceProxy.ProxyTo(svcVisit))
		visitAdmin.POST("/payment", serviceProxy.ProxyTo(svcVisit))
	}

	// ==================== 药品与库存 ====================
	drugs := v1.Group("/drugs")
	drugs.Use(jwtAuth)
	{
		drugs.GET("", serviceProxy.ProxyTo(svcPrescription))
		drugs.GET("/search", serviceProxy.ProxyTo(svcPrescription))
		drugs.GET("/:id", serviceProxy.ProxyTo(svcPrescription))
	}

	drugAdmin := v1.Group("/drugs")
	drugAdmin.Use(jwtAuth, doctorOrAdmin)
	{
		drugAdmin.POST("", serviceProxy.ProxyTo(svcPrescription))
		drugAdmin.PUT("/:id", serviceProxy.ProxyTo(svcPrescription))
		drugAdmin.DELETE("/:id", serviceProxy.ProxyTo(svcPrescription))
	}

	stocks := v1.Group("/stocks")
	stocks.Use(jwtAuth)
	{
		stocks.GET("", serviceProxy.ProxyTo(svcPrescription))
		stocks.GET("/low", serviceProxy.ProxyTo(svcPrescription))
	}

	stockAdmin := v1.Group("/stocks")
	stockAdmin.Use(jwtAuth, doctorOrAdmin)
	{
		stockAdmin.POST("", serviceProxy.ProxyTo(svcPrescription))
	}

	// ==================== 处方 ====================
	prescriptions := v1.Group("/prescriptions")
	prescriptions.Use(jwtAuth)
	{
		prescriptions.GET("", serviceProxy.ProxyTo(svcPrescription))
		prescriptions.GET("/:id", serviceProxy.ProxyTo(svcPrescription))
		prescriptions.GET("/:id/detail", serviceProxy.ProxyTo(svcPrescription))
		prescriptions.GET("/patient/:patientId", serviceProxy.ProxyTo(svcPrescription))
		prescriptions.GET("/doctor/:doctorId", serviceProxy.ProxyTo(svcPrescription))
		prescriptions.GET("/visit/:visitId", serviceProxy.ProxyTo(svcPrescription))
	}

	prescriptionAdmin := v1.Group("/prescriptions")
	prescriptionAdmin.Use(jwtAuth, doctorOrAdmin)
	{
		prescriptionAdmin.POST("", serviceProxy.ProxyTo(svcPrescription))
	}

	// ==================== 订单 ====================
	orders := v1.Group("/orders")
	orders.Use(jwtAuth)
	{
		orders.POST("", serviceProxy.ProxyTo(svcOrder))
		orders.GET("", serviceProxy.ProxyTo(svcOrder))
		orders.GET("/detail", serviceProxy.ProxyTo(svcOrder))
		orders.GET("/:id", serviceProxy.ProxyTo(svcOrder))
		orders.PUT("/status", serviceProxy.ProxyTo(svcOrder))
		orders.POST("/cancel", serviceProxy.ProxyTo(svcOrder))
		orders.GET("/patient/:patientId", serviceProxy.ProxyTo(svcOrder))
		orders.GET("/type/:type", serviceProxy.ProxyTo(svcOrder))
		orders.GET("/status/:status", serviceProxy.ProxyTo(svcOrder))
	}

	// ==================== 支付 ====================
	// 支付宝异步回调必须公开访问
	paymentsPublic := v1.Group("/payments")
	{
		paymentsPublic.GET("/alipay/return", serviceProxy.ProxyTo(svcPayment))
		paymentsPublic.POST("/alipay/notify", serviceProxy.ProxyTo(svcPayment))
	}

	payments := v1.Group("/payments")
	payments.Use(jwtAuth)
	{
		payments.POST("", serviceProxy.ProxyTo(svcPayment))
		payments.GET("", serviceProxy.ProxyTo(svcPayment))
		payments.GET("/list", serviceProxy.ProxyTo(svcPayment))
		payments.GET("/stats", serviceProxy.ProxyTo(svcPayment))
		payments.GET("/patient/:patientId", serviceProxy.ProxyTo(svcPayment))
		payments.GET("/type/:type", serviceProxy.ProxyTo(svcPayment))
		payments.GET("/status/:status", serviceProxy.ProxyTo(svcPayment))
		payments.POST("/cancel", serviceProxy.ProxyTo(svcPayment))
		payments.POST("/refund", serviceProxy.ProxyTo(svcPayment))
		payments.GET("/mock/pay", serviceProxy.ProxyTo(svcPayment))
	}

	// ==================== 健康直播 ====================
	// 观看端对所有人开放（匿名可看），开播与管理仅医生/管理员
	lives := v1.Group("/lives")
	lives.Use(optionalAuth)
	{
		lives.GET("", serviceProxy.ProxyTo(svcLive))
		lives.GET("/stats", serviceProxy.ProxyTo(svcLive))
		lives.GET("/:id", serviceProxy.ProxyTo(svcLive))
		lives.GET("/:id/play", serviceProxy.ProxyTo(svcLive))
	}

	liveAdmin := v1.Group("/lives")
	liveAdmin.Use(jwtAuth, doctorOrAdmin)
	{
		liveAdmin.POST("", serviceProxy.ProxyTo(svcLive))
		liveAdmin.PUT("/:id", serviceProxy.ProxyTo(svcLive))
		liveAdmin.POST("/:id/start", serviceProxy.ProxyTo(svcLive))
		liveAdmin.POST("/:id/stop", serviceProxy.ProxyTo(svcLive))
		liveAdmin.DELETE("/:id", serviceProxy.ProxyTo(svcLive))
	}

	// 404 统一响应
	r.NoRoute(func(c *gin.Context) {
		utils.Error(c, http.StatusNotFound, "接口不存在: "+c.Request.URL.Path)
	})

	logger.Info("routes setup completed")
}
