package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gateway/internal/config"
	"gateway/internal/middleware"
	"gateway/internal/proxy"
	"gateway/internal/router"
	"gateway/internal/utils"
	database "yiliao_system/pkg/database"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func main() {
	// 1. 加载配置
	cfg := config.LoadConfig()

	// 2. 初始化日志
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
	})
	logger.SetOutput(os.Stdout)
	logger.SetLevel(logrus.InfoLevel)

	// 3. 可选：初始化 Consul 服务发现（失败不阻断网关启动，回退到静态配置地址）
	var consulClient *database.ConsulClient
	if cfg.Consul.Enabled {
		client, err := database.NewConsulClient(cfg.Consul.Address, logger)
		if err != nil {
			logger.Warnf("consul client init failed, fallback to static config: %v", err)
		} else {
			consulClient = client
			if err := client.RegisterService(
				cfg.Consul.ServiceID,
				cfg.Consul.ServiceName,
				cfg.Consul.ServicePort,
				cfg.Consul.ServiceAddress,
				cfg.Consul.CheckInterval,
				cfg.Consul.Timeout,
			); err != nil {
				logger.Warnf("consul service register failed: %v", err)
			}
		}
	}

	// 4. 初始化服务代理
	serviceProxy := proxy.NewServiceProxy(consulClient, logger, cfg)

	// 5. 设置 Gin 模式
	if cfgServerEnvironment() == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 6. JWT 密钥：优先环境变量，其次配置文件
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = viper.GetString("jwt.secret")
	}

	// 7. 初始化 Gin 引擎与全局中间件
	r := gin.New()
	r.Use(middleware.Recovery(logger))
	r.Use(middleware.Logger(logger))
	r.Use(middleware.CORS())
	r.Use(middleware.RateLimit(viper.GetInt("rate_limit.requests_per_second")))
	r.Use(middleware.TraceID())

	// 8. 健康检查（仅代表网关自身存活，不探测下游）
	r.GET("/health", func(c *gin.Context) {
		services := make(map[string]string, len(cfg.Route.List()))
		for _, item := range cfg.Route.List() {
			status := "disabled"
			if item.Enabled {
				status = item.Address
			}
			services[item.Name] = status
		}
		utils.Success(c, gin.H{
			"status":     "ok",
			"service":    cfg.Consul.ServiceName,
			"time":       time.Now().Format("2006-01-02 15:04:05"),
			"downstream": services,
		})
	})

	// 9. 注册业务路由
	router.SetupRoutes(r, serviceProxy, logger, jwtSecret)

	// 10. 启动 HTTP 服务
	port := viper.GetString("server.port")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  cfg.Timeout.Read,
		WriteTimeout: cfg.Timeout.Write,
		IdleTimeout:  cfg.Timeout.Idle,
	}

	go func() {
		logger.Infof("gateway server starting on port %s (env=%s)", port, cfgServerEnvironment())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("gateway server failed to start: %v", err)
		}
	}()

	// 11. 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down gateway server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if consulClient != nil {
		if err := consulClient.DeregisterService(cfg.Consul.ServiceID); err != nil {
			logger.Warnf("consul deregister failed: %v", err)
		}
	}

	if err := srv.Shutdown(ctx); err != nil {
		logger.Errorf("gateway server forced to shutdown: %v", err)
	}

	logger.Info("gateway server exited")
}

// cfgServerEnvironment 读取运行环境
func cfgServerEnvironment() string {
	return viper.GetString("server.environment")
}
