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

	"user-service/internal/config"
	"user-service/internal/discovery"
	"user-service/internal/handler"
	"user-service/internal/middleware"
	"user-service/internal/model"
	"user-service/internal/repository"
	"user-service/internal/router"
	"user-service/internal/service"

	pkgconfig "yiliao_system/pkg/config"
	pkginit "yiliao_system/pkg/init"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// 1. 加载配置文件（从文件、环境变量或默认值）
	cfg, err := config.LoadConfig()
	if err != nil {
		// 配置加载失败属于致命错误，直接退出
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. 初始化日志实例（使用 logrus，配置为 JSON 格式输出）
	logInstance := logrus.New()
	logInstance.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02 15:04:05", // 设置时间格式
	})
	logInstance.SetOutput(os.Stdout)       // 输出到标准输出
	logInstance.SetLevel(logrus.InfoLevel) // 设置日志级别为 Info

	// 3. 构建 MySQL 数据库连接 DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.MySQL.Username,
		cfg.MySQL.Password,
		cfg.MySQL.Host,
		cfg.MySQL.Port,
		cfg.MySQL.Database,
		cfg.MySQL.Charset,
	)

	// 4. 使用 GORM 连接数据库
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 开启 SQL 日志
	})
	if err != nil {
		logInstance.Fatalf("Failed to connect to database: %v", err)
	}

	// 5. 获取底层的 sql.DB 对象，用于设置连接池参数
	sqlDB, err := db.DB()
	if err != nil {
		logInstance.Fatalf("Failed to get database instance: %v", err)
	}
	// 配置连接池
	sqlDB.SetMaxOpenConns(cfg.MySQL.MaxConnections)     // 最大打开连接数
	sqlDB.SetMaxIdleConns(cfg.MySQL.MaxIdleConnections) // 最大空闲连接数
	sqlDB.SetConnMaxLifetime(cfg.MySQL.MaxLifetime)     // 连接最大生命周期

	// 7. 自动迁移数据库表结构（根据 model.User 定义）
	if err := db.AutoMigrate(&model.User{}); err != nil {
		logInstance.Fatalf("Failed to migrate database: %v", err)
	}

	// 8. 初始化 Redis 服务
	servicesConfig := &pkgconfig.ServicesConfig{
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

	// 初始化服务，Redis 连接失败不会导致服务启动失败
	if err := pkginit.InitServices(servicesConfig); err != nil {
		logInstance.Warnf("Warning: Failed to initialize services (Redis might be unavailable): %v", err)
		// 继续启动服务，Redis 作为可选服务
	} else {
		defer pkginit.CloseServices()
	}

	// 9. 初始化 Repository、Service 和 Handler（依赖注入）
	userRepo := repository.NewUserRepository(db)                                        // 数据访问层
	userService := service.NewUserService(userRepo, cfg.JWT.Secret, cfg.JWT.ExpireHour) // 业务逻辑层
	userHandler := handler.NewUserHandler(userService)                                  // HTTP 请求处理层

	// 8. 设置 JWT 密钥到中间件（用于后续鉴权）
	middleware.SetJWTSecret(cfg.JWT.Secret)

	// 开发环境自动初始化默认管理员账号（admin / admin123），便于本地登录
	if cfg.Server.Environment != "production" {
		if err := userService.EnsureDefaultAdmin(); err != nil {
			logInstance.Warnf("Failed to ensure default admin: %v", err)
		}
	}

	// 9. 可选：初始化 Consul 服务发现客户端（如果配置启用）
	var consulClient *discovery.ConsulClient
	if cfg.Consul.Enabled {
		consulClient, err = discovery.NewConsulClient(cfg.Consul.Address, logInstance)
		if err != nil {
			logInstance.Fatalf("Failed to connect to Consul: %v", err)
		}

		// 将当前服务注册到 Consul
		if err := consulClient.RegisterService(cfg); err != nil {
			logInstance.Fatalf("Failed to register service: %v", err)
		}
	}

	// 10. 设置 Gin 运行模式（生产环境关闭调试模式）
	if cfg.Server.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 11. 创建 Gin 引擎并注册中间件（恢复、日志、CORS）
	r := gin.New()
	r.Use(middleware.Recovery()) // 捕获 panic 并恢复
	r.Use(middleware.Logger())   // 记录 HTTP 请求日志
	r.Use(middleware.CORS())     // 跨域支持

	// 12. 注册路由（将用户相关的路由绑定到 handler）
	router.SetupRoutes(r, userHandler)

	// 13. 创建 HTTP 服务器实例，配置超时参数
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second, // 读取请求超时
		WriteTimeout: 15 * time.Second, // 写入响应超时
		IdleTimeout:  60 * time.Second, // 保持连接超时
	}

	// 14. 启动 HTTP 服务器（在 goroutine 中运行，避免阻塞）
	go func() {
		logInstance.Infof("🚀 User service starting on port %s", cfg.Server.Port)
		logInstance.Infof("🌍 Environment: %s", cfg.Server.Environment)
		logInstance.Infof("📝 Service name: %s", cfg.Server.Name)
		logInstance.Infof("🔗 Database: %s:%d/%s", cfg.MySQL.Host, cfg.MySQL.Port, cfg.MySQL.Database)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logInstance.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 15. 监听系统信号（优雅关闭）
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // 监听 Ctrl+C 和终止信号
	<-quit                                               // 阻塞等待信号
	logInstance.Info("🛑 Shutting down user service...")

	// 16. 创建超时上下文，用于控制关闭操作的等待时间
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 17. 如果启用了 Consul，从 Consul 注销服务
	if consulClient != nil {
		if err := consulClient.DeregisterService(cfg.Consul.ServiceID); err != nil {
			logInstance.Errorf("Failed to deregister service: %v", err)
		}
	}

	// 18. 优雅关闭 HTTP 服务器（等待现有请求处理完成）
	if err := srv.Shutdown(ctx); err != nil {
		logInstance.Fatalf("Server forced to shutdown: %v", err)
	}

	// 19. 关闭数据库连接
	if sqlDB != nil {
		sqlDB.Close()
	}

	logInstance.Info("✅ User service exited")
}
