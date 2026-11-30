package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"payment-service/internal/client"
	"payment-service/internal/grpc"
	"payment-service/internal/handler"
	"payment-service/internal/model"
	"payment-service/internal/repository"
	"payment-service/internal/router"
	"payment-service/internal/service"

	pkgconfig "yiliao_system/pkg/config"
	pkginit "yiliao_system/pkg/init"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	grpcx "google.golang.org/grpc"

	pb "yiliao_system/proto/go/proto"
)

func main() {
	// 1. 加载配置
	cfg := loadConfig()

	// 2. 初始化日志
	logInstance := initLogger()
	logInstance.Info("🚀 Payment service starting...")

	// 3. 初始化所有服务（MySQL、Redis、RabbitMQ、MongoDB）
	servicesConfig := cfg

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

	// 5. 初始化 Consul 服务发现客户端
	consulClient := pkginit.GetConsul()
	// 将当前服务注册到 Consul（未启用 Consul 时跳过，走静态地址）
	if consulClient != nil {
		if err := consulClient.RegisterService(
			viper.GetString("consul.service_id"),
			viper.GetString("consul.service_name"),
			viper.GetInt("consul.service_port"),
			viper.GetString("consul.service_address"),
			viper.GetString("consul.check_interval"),
			viper.GetString("consul.timeout"),
		); err != nil {
			logInstance.Fatalf("Failed to register service: %v", err)
		}
	} else {
		logInstance.Warn("Consul is not available, service discovery disabled")
	}
	//if viper.GetBool("consul.enabled") {
	//	var err error
	//	consulClient, err = discovery.NewConsulClient(viper.GetString("consul.address"), logInstance)
	//	if err != nil {
	//		logInstance.Fatalf("Failed to connect to Consul: %v", err)
	//	}
	//
	//	// 将当前服务注册到 Consul
	//	if err := consulClient.RegisterService(
	//		viper.GetString("consul.service_id"),
	//		viper.GetString("consul.service_name"),
	//		viper.GetInt("consul.service_port"),
	//		viper.GetString("consul.service_address"),
	//		viper.GetString("consul.check_interval"),
	//		viper.GetString("consul.timeout"),
	//	); err != nil {
	//		logInstance.Fatalf("Failed to register service: %v", err)
	//	}
	//}

	// 6. 初始化支付宝客户端
	var alipayClient client.AlipayClient
	if viper.GetBool("alipay.enabled") {
		alipayConfig := client.AlipayConfig{
			AppID:      viper.GetString("alipay.app_id"),
			PrivateKey: viper.GetString("alipay.private_key"),
			PublicKey:  viper.GetString("alipay.public_key"),
			GatewayURL: viper.GetString("alipay.gateway_url"),
			ReturnURL:  viper.GetString("alipay.return_url"),
			NotifyURL:  viper.GetString("alipay.notify_url"),
		}
		alipayClient = client.NewAlipayClient(alipayConfig, logInstance)
	}

	// 7. 初始化就诊服务客户端（Consul 不可用时使用静态地址）
	visitClient := client.NewVisitClient(viper.GetString("services.visit.address"))

	// 7. 自动迁移数据库表
	if err := autoMigrate(db); err != nil {
		logInstance.Fatalf("Failed to migrate database: %v", err)
	}

	// 8. 初始化仓库
	paymentRepo := repository.NewPaymentRepository(db)

	// 9. 初始化服务
	paymentService := service.NewPaymentService(paymentRepo, alipayClient, visitClient, logInstance, viper.GetBool("mock.enabled"))

	// 10. 初始化处理器
	paymentHandler := handler.NewPaymentHandler(paymentService, logInstance)

	// 11. 初始化gRPC服务器
	grpcServer := grpc.NewPaymentGRPCServer(paymentService)
	s := grpcx.NewServer()
	pb.RegisterPaymentServiceServer(s, grpcServer)

	// 12. 设置路由
	r := router.SetupRoutes(paymentHandler)

	// 13. 创建 HTTP 服务器实例
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", viper.GetInt("service.port")),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 14. 创建gRPC服务器监听
	grpcPort := viper.GetInt("service.port") + 1000 // gRPC端口比HTTP端口高1000
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", grpcPort))
	if err != nil {
		logInstance.Fatalf("Failed to listen for gRPC: %v", err)
	}

	// 15. 启动gRPC服务器（在goroutine中运行）
	go func() {
		logInstance.Infof("🚀 Payment gRPC service starting on port %d", grpcPort)
		if err := s.Serve(lis); err != nil {
			logInstance.Fatalf("Failed to start gRPC server: %v", err)
		}
	}()

	// 16. 启动HTTP服务器（在goroutine中运行）
	go func() {
		logInstance.Infof("🚀 Payment service starting on port %d", viper.GetInt("service.port"))
		logInstance.Infof("🌍 Environment: %s", viper.GetString("service.environment"))
		logInstance.Infof("📝 Service name: %s", viper.GetString("service.name"))
		logInstance.Infof("🔗 Database: %s:%d/%s", viper.GetString("mysql.host"), viper.GetInt("mysql.port"), viper.GetString("mysql.database"))
		logInstance.Infof("🔍 Consul: %s", viper.GetString("consul.address"))
		logInstance.Infof("💳 Alipay: %s", viper.GetString("alipay.gateway_url"))
		logInstance.Infof("📞 gRPC port: %d", grpcPort)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logInstance.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 17. 监听系统信号（优雅关闭）
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // 监听 Ctrl+C 和终止信号
	<-quit                                               // 阻塞等待信号
	logInstance.Info("🛑 Shutting down payment service...")

	// 18. 创建超时上下文，用于控制关闭操作的等待时间
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 19. 如果启用了 Consul，从 Consul 注销服务
	if consulClient != nil {
		if err := consulClient.DeregisterService(cfg.Consul.ServiceID); err != nil {
			logInstance.Errorf("Failed to deregister service: %v", err)
		}
	}

	// 20. 关闭gRPC服务器
	logInstance.Info("🛑 Shutting down gRPC server...")
	s.GracefulStop()

	// 21. 优雅关闭 HTTP 服务器（等待现有请求处理完成）
	if err := srv.Shutdown(ctx); err != nil {
		logInstance.Fatalf("Server forced to shutdown: %v", err)
	}

	logInstance.Info("✅ Payment service exited")
}

func loadConfig() *pkgconfig.ServicesConfig {
	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("../config")
	viper.AddConfigPath("../../config")
	viper.AddConfigPath("$HOME/.config/payment-service")

	// 支持环境变量覆盖敏感配置，例如 ALIPAY_PRIVATE_KEY 覆盖 alipay.private_key
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}

	var cfg pkgconfig.ServicesConfig
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("Failed to unmarshal config: %v", err)
	}

	return &cfg
}

// initLogger 初始化日志
func initLogger() *logrus.Logger {
	logger := logrus.New()

	logLevel := viper.GetString("log.level")
	switch logLevel {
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

	logFormat := viper.GetString("log.format")
	if logFormat == "json" {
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
		&model.Payment{},
	)
}
