package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"order-service/internal/config"
	"order-service/internal/discovery"
	"order-service/internal/handler"
	"order-service/internal/model"
	"order-service/internal/repository"
	"order-service/internal/router"
	"order-service/internal/service"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 全局变量
var (
	db     *gorm.DB
	consul *discovery.ConsulService
)

func main() {
	// 1. 加载配置
	cfg := loadConfig()
	
	// 2. 初始化日志
	logInstance := initLogger(cfg)
	logInstance.Info("🚀 Order service starting...")
	
	// 3. 初始化数据库
	if err := initDatabase(cfg); err != nil {
		logInstance.Fatalf("Failed to initialize database: %v", err)
	}
	
	// 4. 初始化服务发现
	if cfg.Consul.Enabled {
		var err error
		consul, err = discovery.NewConsulService(
			cfg.Consul.Address,
			cfg.Consul.ServiceName,
			cfg.Consul.ServiceID,
			cfg.Consul.ServicePort,
			cfg.Consul.ServiceAddress,
			cfg.Consul.CheckInterval,
			logInstance,
		)
		if err != nil {
			logInstance.Fatalf("Failed to initialize consul: %v", err)
		}
		
		// 注册服务
		if err := consul.RegisterService(); err != nil {
			logInstance.Fatalf("Failed to register service: %v", err)
		}
		
		// 优雅关闭时注销服务
		defer func() {
			if err := consul.DeregisterService(); err != nil {
				logInstance.Errorf("Failed to deregister service: %v", err)
			}
		}()
	}
	
	// 5. 初始化依赖
	orderRepo := repository.NewOrderRepository(db)
	orderService := service.NewOrderService(orderRepo, logInstance)
	orderHandler := handler.NewOrderHandler(orderService, logInstance)
	
	// 6. 设置路由
	r := router.SetupRouter(orderHandler)
	
	// 添加健康检查接口
	r.GET("/api/v1/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"service": cfg.Service.Name,
			"version": "1.0.0",
		})
	})
	
	// 7. 启动服务器
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Service.Port),
		Handler: r,
	}
	
	// 异步启动服务器
	go func() {
		logInstance.Infof("Server is running on port %d", cfg.Service.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logInstance.Fatalf("Failed to start server: %v", err)
		}
	}()
	
	// 8. 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	logInstance.Info("Shutting down server...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	if err := server.Shutdown(ctx); err != nil {
		logInstance.Fatalf("Server forced to shutdown: %v", err)
	}
	
	logInstance.Info("Server exited")
}

// loadConfig 加载配置
func loadConfig() *config.Config {
	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("../config")
	viper.AddConfigPath("../../config")
	
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}
	
	var cfg config.Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("Failed to unmarshal config: %v", err)
	}
	
	return &cfg
}

// initLogger 初始化日志
func initLogger(cfg *config.Config) *logrus.Logger {
	logger := logrus.New()
	
	// 设置日志级别
	level, err := logrus.ParseLevel(cfg.Log.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)
	
	// 设置日志格式
	if cfg.Log.Format == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
		})
	}
	
	return logger
}

// initDatabase 初始化数据库
func initDatabase(cfg *config.Config) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.MySQL.Username,
		cfg.MySQL.Password,
		cfg.MySQL.Host,
		cfg.MySQL.Port,
		cfg.MySQL.Database,
		cfg.MySQL.Charset,
	)
	
	// 配置GORM日志
	gormLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logger.Info,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)
	
	// 连接数据库
	var err error
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return fmt.Errorf("failed to connect database: %w", err)
	}
	
	// 获取底层SQL DB
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get database: %w", err)
	}
	
	// 设置连接池参数
	sqlDB.SetMaxIdleConns(cfg.MySQL.MaxIdleConnections)
	sqlDB.SetMaxOpenConns(cfg.MySQL.MaxConnections)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.MySQL.MaxLifetime) * time.Second)
	
	// 自动迁移
	if err := db.AutoMigrate(&model.Order{}); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}
	
	return nil
}
