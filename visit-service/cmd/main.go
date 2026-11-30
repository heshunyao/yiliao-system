package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"visit-service/internal/client"
	"visit-service/internal/config"
	"visit-service/internal/discovery"
	"visit-service/internal/handler"
	"visit-service/internal/model"
	"visit-service/internal/repository"
	"visit-service/internal/router"
	"visit-service/internal/service"

	"github.com/hashicorp/consul/api"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 初始化日志
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.SetOutput(os.Stdout)
	logger.SetLevel(logrus.InfoLevel)

	logger.Info("🚀 Visit service starting...")

	// 加载配置
	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath("../config")
	viper.AddConfigPath("./config")
	
	if err := viper.ReadInConfig(); err != nil {
		logger.Fatal("Failed to read config file", logrus.Fields{"error": err})
	}

	var cfg config.Config
	if err := viper.Unmarshal(&cfg); err != nil {
		logger.Fatal("Failed to unmarshal config", logrus.Fields{"error": err})
	}

	// 设置Gin模式
	if cfg.Service.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 初始化数据库
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.MySQL.Username,
		cfg.MySQL.Password,
		cfg.MySQL.Host,
		cfg.MySQL.Port,
		cfg.MySQL.Database,
		cfg.MySQL.Charset)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Fatal("Failed to connect to database", logrus.Fields{"error": err})
	}

	// 自动迁移数据库表
	if err := db.AutoMigrate(&model.Visit{}); err != nil {
		logger.Fatal("Failed to migrate database", logrus.Fields{"error": err})
	}
	logger.Info("MySQL initialized successfully")

	// 初始化Consul
	var consulClient *api.Client
	if cfg.Consul.Enabled {
		consulClient, err = discovery.InitConsul(&cfg, logger)
		if err != nil {
			logger.Warn("Failed to initialize consul, fallback to static service addresses", logrus.Fields{"error": err})
			consulClient = nil
		} else if err := discovery.RegisterService(consulClient, &cfg, logger); err != nil {
			logger.Fatal("Failed to register service", logrus.Fields{"error": err})
		} else {
			defer discovery.DeregisterService(consulClient, cfg.Consul.ServiceID, logger)
		}
	}

	// 初始化客户端
	doctorClient := client.NewDoctorClient(consulClient, logger, cfg.Services.Doctor.Address)
	paymentClient := client.NewPaymentClient(consulClient, logger, cfg.Services.Payment.Address)

	// 初始化仓库
	visitRepo := repository.NewVisitRepository(db)

	// 初始化服务
	visitService := service.NewVisitService(visitRepo, doctorClient, paymentClient, logger)

	// 初始化处理器
	visitHandler := handler.NewVisitHandler(visitService, logger)

	// 设置路由
	r := router.SetupRouter(visitHandler)

	// 创建HTTP服务器
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Service.Port),
		Handler: r,
	}

	// 启动服务器（非阻塞）
	go func() {
		logger.Infof("🚀 Visit service starting on port %d", cfg.Service.Port)
		logger.Infof("🌍 Environment: %s", cfg.Service.Environment)
		logger.Infof("📝 Service name: %s", cfg.Service.Name)
		logger.Infof("🔗 Database: %s:%d/%s", cfg.MySQL.Host, cfg.MySQL.Port, cfg.MySQL.Database)
		
		if cfg.Consul.Enabled {
			logger.Infof("🔍 Consul: %s", cfg.Consul.Address)
		}

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", logrus.Fields{"error": err})
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// 设置关闭超时
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", logrus.Fields{"error": err})
	}

	logger.Info("Server exited")
}
