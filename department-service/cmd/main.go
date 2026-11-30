package main

import (
	"context"
	"department-service/internal/client"
	"department-service/internal/config"
	"department-service/internal/discovery"
	"department-service/internal/handler"
	"department-service/internal/model"
	"department-service/internal/repository"
	"department-service/internal/router"
	"department-service/internal/service"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	pkgconfig "yiliao_system/pkg/config"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"

	pkginit "yiliao_system/pkg/init"
)

func main() {
	// 1. 加载配置
	cfg := loadConfig()

	// 2. 初始化日志
	logInstance := initLogger(cfg)
	logInstance.Info("🚀 Department service starting...")

	// 3. 初始化所有服务（MySQL、Redis、RabbitMQ、MongoDB）
	servicesConfig := &pkgconfig.ServicesConfig{
		MySQL: pkgconfig.MySQLConfig{
			Host:        cfg.MySQL.Host,
			Port:        cfg.MySQL.Port,
			Username:    cfg.MySQL.Username,
			Password:    cfg.MySQL.Password,
			Database:    cfg.MySQL.Database,
			Charset:     cfg.MySQL.Charset,
			MaxConns:    cfg.MySQL.MaxConnections,
			IdleConns:   cfg.MySQL.MaxIdleConnections,
			ConnMaxLife: cfg.MySQL.MaxLifetime,
			LogLevel:    "info",
		},
		Redis: pkgconfig.RedisConfig{
			Enabled:      cfg.Redis.Enabled,
			Host:         cfg.Redis.Host,
			Port:         cfg.Redis.Port,
			Password:     cfg.Redis.Password,
			DB:           cfg.Redis.DB,
			PoolSize:     cfg.Redis.PoolSize,
			MinIdle:      cfg.Redis.MinIdleConns,
			MaxRetries:   3,
			DialTimeout:  cfg.Redis.DialTimeout,
			ReadTimeout:  cfg.Redis.ReadTimeout,
			WriteTimeout: cfg.Redis.WriteTimeout,
			PoolTimeout:  5 * time.Second,
		},
	}

	if err := pkginit.InitServices(servicesConfig); err != nil {
		logInstance.Fatalf("Failed to initialize services: %v", err)
	}
	defer pkginit.CloseServices()

	// 4. 获取数据库连接
	mysqlManager := pkginit.GetMySQL()
	if mysqlManager == nil {
		logInstance.Fatal("Failed to get MySQL connection")
	}
	db := mysqlManager.GetDB()

	// 5. 自动迁移数据库表
	if err := autoMigrate(db); err != nil {
		logInstance.Fatalf("Failed to migrate database: %v", err)
	}

	// 6. 初始化仓库
	departmentRepo := repository.NewDepartmentRepository(db)

	// 7. 初始化服务发现客户端
	var consulClient *discovery.ConsulClient
	var doctorClient client.DoctorServiceAPI
	if cfg.Consul.Enabled {
		var err error
		consulClient, err = discovery.NewConsulClient(cfg.Consul.Address, logInstance)
		if err != nil {
			logInstance.Warnf("Warning: Failed to initialize Consul client: %v", err)
			logInstance.Info("Using fallback address for service calls")
		} else {
			// 注册服务到Consul
			if err := consulClient.RegisterService(cfg); err != nil {
				logInstance.Fatalf("Failed to register service with Consul: %v", err)
			}
			// 注册服务注销
			defer func() {
				if err := consulClient.DeregisterService(cfg.Consul.ServiceID); err != nil {
					logInstance.Errorf("Failed to deregister service: %v", err)
				}
			}()
		}
	}

	// 8. 初始化医生服务客户端（openFeign风格）
	doctorClient = client.NewDoctorServiceClient(consulClient, logInstance)

	// 9. 初始化服务
	departmentService := service.NewDepartmentService(departmentRepo, doctorClient)

	// 10. 初始化处理器
	departmentHandler := handler.NewDepartmentHandler(departmentService)

	// 11. 设置路由
	r := router.SetupRoutes(departmentHandler)

	// 12. 创建HTTP服务器
	addr := fmt.Sprintf(":%d", cfg.Service.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	logInstance.Infof("🚀 Department service starting on port %d", cfg.Service.Port)
	logInstance.Infof("🌍 Environment: %s", cfg.Service.Environment)
	logInstance.Infof("📝 Service name: %s", cfg.Service.Name)
	logInstance.Infof("🔗 Database: %s:%d/%s", cfg.MySQL.Host, cfg.MySQL.Port, cfg.MySQL.Database)
	logInstance.Infof("🔍 Consul: %s", cfg.Consul.Address)

	// 启动服务器
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logInstance.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// 保持服务运行
	logInstance.Info("Service is running. Press Ctrl+C to stop.")
	<-quit
	logInstance.Info("Shutting down server...")

	// 优雅关闭服务器
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logInstance.Fatalf("Server forced to shutdown: %v", err)
	}

	logInstance.Info("Server exiting")
}

func loadConfig() *config.Config {
	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("../config")
	viper.AddConfigPath("../../config")
	viper.AddConfigPath("$HOME/.config/department-service")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}

	var cfg config.Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("Failed to unmarshal config: %v", err)
	}

	return &cfg
}

func initLogger(cfg *config.Config) *logrus.Logger {
	logger := logrus.New()

	switch cfg.Log.Level {
	case "debug":
		logger.SetLevel(logrus.DebugLevel)
	case "info":
		logger.SetLevel(logrus.InfoLevel)
	case "warn":
		logger.SetLevel(logrus.WarnLevel)
	case "error":
		logger.SetLevel(logrus.ErrorLevel)
	default:
		logger.SetLevel(logrus.InfoLevel)
	}

	if cfg.Log.Format == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})
	}

	return logger
}



func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.Department{},
	)
}
