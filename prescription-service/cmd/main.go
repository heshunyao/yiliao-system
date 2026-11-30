package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	
	"prescription-service/internal/client"
	"prescription-service/internal/config"
	"prescription-service/internal/discovery"
	"prescription-service/internal/handler"
	"prescription-service/internal/model"
	"prescription-service/internal/repository"
	"prescription-service/internal/router"
	"prescription-service/internal/service"
	
	pkgconfig "yiliao_system/pkg/config"
	pkginit "yiliao_system/pkg/init"
	
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func main() {
	// 1. 加载配置
	cfg := loadConfig()
	
	// 2. 初始化日志
	logInstance := initLogger(cfg)
	logInstance.Info("🚀 Prescription service starting...")
	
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
	
	// 5. 初始化 Consul 服务发现客户端（失败不阻断启动，下游调用回退静态地址）
	var consulClient *discovery.ConsulClient
	if cfg.Consul.Enabled {
		client, err := discovery.NewConsulClient(cfg.Consul.Address, logInstance)
		if err != nil {
			logInstance.Warnf("Failed to connect to Consul, fallback to static address: %v", err)
		} else {
			consulClient = client
			if err := consulClient.RegisterService(cfg); err != nil {
				logInstance.Warnf("Failed to register service to Consul: %v", err)
			}
		}
	}
	
	// 6. 自动迁移数据库表
	if err := autoMigrate(db); err != nil {
		logInstance.Fatalf("Failed to migrate database: %v", err)
	}
	
	// 7. 初始化仓库
	drugRepo := repository.NewDrugRepository(db)
	stockRepo := repository.NewStockRepository(db)
	prescriptionRepo := repository.NewPrescriptionRepository(db)
	
	// 8. 初始化医生客户端（Consul 不可用时使用静态地址）
	doctorClient := client.NewDoctorClient(consulClient, logInstance, cfg.Services.Doctor.Address)
	
	// 9. 初始化服务
	drugService := service.NewDrugService(drugRepo, stockRepo)
	stockService := service.NewStockService(stockRepo, drugRepo)
	prescriptionService := service.NewPrescriptionService(prescriptionRepo, drugRepo, stockRepo, doctorClient)
	
	// 10. 初始化处理器
	prescriptionHandler := handler.NewPrescriptionHandler(drugService, stockService, prescriptionService, logInstance)
	
	// 11. 设置路由
	r := router.SetupRoutes(prescriptionHandler)
	
	// 11. 创建 HTTP 服务器实例
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Service.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	
	// 12. 启动服务器（在 goroutine 中运行）
	go func() {
		logInstance.Infof("🚀 Prescription service starting on port %d", cfg.Service.Port)
		logInstance.Infof("🌍 Environment: %s", cfg.Service.Environment)
		logInstance.Infof("📝 Service name: %s", cfg.Service.Name)
		logInstance.Infof("🔗 Database: %s:%d/%s", cfg.MySQL.Host, cfg.MySQL.Port, cfg.MySQL.Database)
		logInstance.Infof("🔍 Consul: %s", cfg.Consul.Address)
		
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logInstance.Fatalf("Failed to start server: %v", err)
		}
	}()
	
	// 13. 监听系统信号（优雅关闭）
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // 监听 Ctrl+C 和终止信号
	<-quit                                               // 阻塞等待信号
	logInstance.Info("🛑 Shutting down prescription service...")
	
	// 14. 创建超时上下文，用于控制关闭操作的等待时间
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	// 15. 如果启用了 Consul，从 Consul 注销服务
	if consulClient != nil {
		if err := consulClient.DeregisterService(cfg.Consul.ServiceID); err != nil {
			logInstance.Errorf("Failed to deregister service: %v", err)
		}
	}
	
	// 16. 优雅关闭 HTTP 服务器（等待现有请求处理完成）
	if err := srv.Shutdown(ctx); err != nil {
		logInstance.Fatalf("Server forced to shutdown: %v", err)
	}
	
	logInstance.Info("✅ Prescription service exited")
}

// loadConfig 加载配置
func loadConfig() *config.Config {
	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("../config")
	viper.AddConfigPath("../../config")
	viper.AddConfigPath("$HOME/.config/prescription-service")
	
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

// autoMigrate 自动迁移数据库表
func autoMigrate(db interface{}) error {
	database := db.(interface{ AutoMigrate(...interface{}) error })
	return database.AutoMigrate(
		&model.Drug{},
		&model.DrugStock{},
		&model.Prescription{},
		&model.PrescriptionItem{},
	)
}
