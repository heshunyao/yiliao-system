package main

import (
	"context"
	"doctor-service/internal/config"
	"doctor-service/internal/discovery"
	"doctor-service/internal/grpc"
	"doctor-service/internal/handler"
	"doctor-service/internal/model"
	"doctor-service/internal/repository"
	"doctor-service/internal/router"
	"doctor-service/internal/service"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	pkgconfig "yiliao_system/pkg/config"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	grpcx "google.golang.org/grpc"
	"gorm.io/gorm"

	pkginit "yiliao_system/pkg/init"
	pb "yiliao_system/proto/go/proto"
)

func main() {
	// 1. 加载配置
	cfg := loadConfig()

	// 2. 初始化日志
	logInstance := initLogger(cfg)
	logInstance.Info("🚀 Doctor service starting...")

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
	doctorRepo := repository.NewDoctorRepository(db)
	scheduleRepo := repository.NewScheduleRepository(db)

	// 7. 初始化服务
	doctorService := service.NewDoctorService(doctorRepo)
	scheduleService := service.NewScheduleService(scheduleRepo, doctorRepo)

	// 8. 初始化处理器
	doctorHandler := handler.NewDoctorHandler(doctorService, scheduleService)

	// 9. 设置路由
	r := router.SetupRoutes(doctorHandler)

	// 10. 初始化gRPC服务器
	grpcServer := grpc.NewDoctorGRPCServer(doctorService)
	s := grpcx.NewServer()
	pb.RegisterDoctorServiceServer(s, grpcServer)

	// 11. 初始化 Consul 服务发现客户端
	var consulClient *discovery.ConsulClient
	if cfg.Consul.Enabled {
		var err error
		consulClient, err = discovery.NewConsulClient(cfg.Consul.Address, logInstance)
		if err != nil {
			logInstance.Fatalf("Failed to connect to Consul: %v", err)
		}

		// 将当前服务注册到 Consul
		if err := consulClient.RegisterService(cfg); err != nil {
			logInstance.Fatalf("Failed to register service: %v", err)
		}
	}

	// 12. 创建 HTTP 服务器实例
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Service.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 13. 创建gRPC服务器监听
	grpcPort := cfg.Service.Port + 1000 // gRPC端口比HTTP端口高1000
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", grpcPort))
	if err != nil {
		logInstance.Fatalf("Failed to listen for gRPC: %v", err)
	}

	// 14. 启动gRPC服务器（在goroutine中运行）
	go func() {
		logInstance.Infof("🚀 Doctor gRPC service starting on port %d", grpcPort)
		if err := s.Serve(lis); err != nil {
			logInstance.Fatalf("Failed to start gRPC server: %v", err)
		}
	}()

	// 15. 启动HTTP服务器（在goroutine中运行）
	go func() {
		logInstance.Infof("🚀 Doctor service starting on port %d", cfg.Service.Port)
		logInstance.Infof("🌍 Environment: %s", cfg.Service.Environment)
		logInstance.Infof("📝 Service name: %s", cfg.Service.Name)
		logInstance.Infof("🔗 Database: %s:%d/%s", cfg.MySQL.Host, cfg.MySQL.Port, cfg.MySQL.Database)
		logInstance.Infof("🔍 Consul: %s", cfg.Consul.Address)
		logInstance.Infof("📞 gRPC port: %d", grpcPort)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logInstance.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 16. 监听系统信号（优雅关闭）
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // 监听 Ctrl+C 和终止信号
	<-quit                                               // 阻塞等待信号
	logInstance.Info("🛑 Shutting down doctor service...")

	// 17. 创建超时上下文，用于控制关闭操作的等待时间
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 18. 如果启用了 Consul，从 Consul 注销服务
	if consulClient != nil {
		if err := consulClient.DeregisterService(cfg.Consul.ServiceID); err != nil {
			logInstance.Errorf("Failed to deregister service: %v", err)
		}
	}

	// 19. 关闭gRPC服务器
	logInstance.Info("🛑 Shutting down gRPC server...")
	s.GracefulStop()

	// 20. 优雅关闭 HTTP 服务器（等待现有请求处理完成）
	if err := srv.Shutdown(ctx); err != nil {
		logInstance.Fatalf("Server forced to shutdown: %v", err)
	}

	logInstance.Info("✅ Doctor service exited")
}

func loadConfig() *config.Config {
	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("../config")
	viper.AddConfigPath("../../config")
	viper.AddConfigPath("$HOME/.config/doctor-service")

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
		&model.Doctor{},
		&model.Schedule{},
	)
}
