package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"live-service/internal/config"
	"live-service/internal/handler"
	"live-service/internal/model"
	"live-service/internal/repository"
	"live-service/internal/router"
	"live-service/internal/service"

	pkgconfig "yiliao_system/pkg/config"
	pkginit "yiliao_system/pkg/init"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

func main() {
	// 1. 加载配置
	cfg := loadConfig()

	// 2. 初始化日志
	logInstance := initLogger(cfg)
	logInstance.Info("🚀 Live service starting...")

	// 3. 初始化基础组件（MySQL、Redis）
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

	// 5. 自动迁移表结构
	if err := autoMigrate(db); err != nil {
		logInstance.Fatalf("Failed to migrate database: %v", err)
	}

	// 6. 依赖装配
	liveRepo := repository.NewLiveRepository(db)
	liveService := service.NewLiveService(liveRepo, *cfg)
	liveHandler := handler.NewLiveHandler(liveService)

	// 7. 注册路由
	r := router.SetupRoutes(liveHandler)

	// 8. 启动 HTTP 服务
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Service.Port),
		Handler: r,
	}
	go func() {
		logInstance.Infof("🚀 Live service listening on port %d", cfg.Service.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logInstance.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 9. 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logInstance.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logInstance.Errorf("Server forced to shutdown: %v", err)
	}
	logInstance.Info("Server exiting")
}

// loadConfig 加载配置文件，支持环境变量覆盖
func loadConfig() *config.Config {
	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("../config")
	viper.AddConfigPath("$HOME/.config/live-service")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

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
		logger.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
	}
	return logger
}

// autoMigrate 自动迁移数据库表
func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&model.LiveRoom{})
}
