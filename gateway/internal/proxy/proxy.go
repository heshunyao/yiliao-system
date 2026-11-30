package proxy

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"

	pkgconfig "yiliao_system/pkg/config"
	database "yiliao_system/pkg/database"

	"gateway/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// hopHeaders 逐跳首部，代理转发时需要剔除
var hopHeaders = map[string]struct{}{
	"Connection":          {},
	"Proxy-Connection":    {},
	"Keep-Alive":          {},
	"Proxy-Authenticate":  {},
	"Proxy-Authorization": {},
	"Te":                  {},
	"Trailer":             {},
	"Transfer-Encoding":   {},
	"Upgrade":             {},
}

// ServiceProxy 负责把网关请求转发到对应的下游微服务
type ServiceProxy struct {
	consulClient *database.ConsulClient
	logger       *logrus.Logger
	config       *pkgconfig.ServicesConfig
	httpClient   *http.Client
}

// NewServiceProxy 创建服务代理
// consulClient 可以为 nil，此时仅使用配置文件中的静态地址
func NewServiceProxy(consulClient *database.ConsulClient, logger *logrus.Logger, cfg *pkgconfig.ServicesConfig) *ServiceProxy {
	readTimeout := cfg.Timeout.Read
	if readTimeout <= 0 {
		readTimeout = 15 * time.Second
	}

	return &ServiceProxy{
		consulClient: consulClient,
		logger:       logger,
		config:       cfg,
		httpClient: &http.Client{
			Timeout: readTimeout,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}

// routeConfig 根据服务名查找配置
func (p *ServiceProxy) routeConfig(serviceName string) (pkgconfig.RouteConfig, bool) {
	for _, rc := range p.config.Route.List() {
		if rc.Name == serviceName {
			return rc, true
		}
	}
	return pkgconfig.RouteConfig{}, false
}

// resolveAddress 解析服务地址：优先 Consul，其次配置文件静态地址
func (p *ServiceProxy) resolveAddress(serviceName string) (string, error) {
	if p.consulClient != nil {
		addr, err := p.consulClient.GetServiceAddress(serviceName)
		if err == nil && addr != "" {
			return addr, nil
		}
		p.logger.WithFields(logrus.Fields{
			"service": serviceName,
			"error":   err,
		}).Warn("consul discovery failed, fallback to static config")
	}

	rc, ok := p.routeConfig(serviceName)
	if !ok {
		return "", fmt.Errorf("service %s not configured", serviceName)
	}
	if !rc.Enabled || rc.Address == "" {
		return "", fmt.Errorf("service %s is disabled or address is empty", serviceName)
	}

	return rc.Address, nil
}

// ProxyTo 返回把请求转发到指定服务的 gin 处理器
func (p *ServiceProxy) ProxyTo(serviceName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		traceID := c.GetString("trace_id")

		addr, err := p.resolveAddress(serviceName)
		if err != nil {
			p.logger.WithFields(logrus.Fields{
				"service":  serviceName,
				"trace_id": traceID,
				"error":    err.Error(),
			}).Error("service unavailable")
			utils.Error(c, http.StatusServiceUnavailable, "服务暂不可用，请稍后重试")
			return
		}

		targetURL := fmt.Sprintf("http://%s%s", addr, c.Request.URL.Path)
		if c.Request.URL.RawQuery != "" {
			targetURL += "?" + c.Request.URL.RawQuery
		}

		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			utils.Error(c, http.StatusBadRequest, "读取请求体失败")
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		proxyReq, err := http.NewRequestWithContext(c.Request.Context(), c.Request.Method, targetURL, bytes.NewBuffer(bodyBytes))
		if err != nil {
			p.logger.WithError(err).Error("failed to build proxy request")
			utils.Error(c, http.StatusInternalServerError, "网关内部错误")
			return
		}

		copyHeaders(proxyReq.Header, c.Request.Header)
		proxyReq.Header.Set("X-Trace-ID", traceID)
		proxyReq.Header.Set("X-Real-IP", c.ClientIP())
		// 将经过 JWT 校验的身份信息传递给下游服务，下游无需再次解析 token
		if userID := c.GetString("user_id"); userID != "" {
			proxyReq.Header.Set("X-User-Id", userID)
		}
		if role := c.GetString("user_role"); role != "" {
			proxyReq.Header.Set("X-User-Role", role)
		}
		if username := c.GetString("user_name"); username != "" {
			proxyReq.Header.Set("X-Username", username)
		}

		resp, err := p.httpClient.Do(proxyReq)
		if err != nil {
			p.logger.WithFields(logrus.Fields{
				"service":  serviceName,
				"target":   targetURL,
				"trace_id": traceID,
				"error":    err.Error(),
			}).Error("proxy request failed")
			utils.Error(c, http.StatusBadGateway, "下游服务调用失败")
			return
		}
		defer resp.Body.Close()

		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			p.logger.WithError(err).Error("failed to read downstream response")
			utils.Error(c, http.StatusBadGateway, "下游服务响应异常")
			return
		}

		p.logger.WithFields(logrus.Fields{
			"service":     serviceName,
			"method":      c.Request.Method,
			"path":        c.Request.URL.Path,
			"target":      targetURL,
			"status":      resp.StatusCode,
			"duration_ms": time.Since(startTime).Milliseconds(),
			"trace_id":    traceID,
			"client_ip":   c.ClientIP(),
		}).Info("proxy request completed")

		copyHeaders(c.Writer.Header(), resp.Header)
		c.Writer.WriteHeader(resp.StatusCode)
		if _, err := c.Writer.Write(respBody); err != nil {
			p.logger.WithError(err).Warn("failed to write downstream response")
		}
	}
}

// copyHeaders 复制请求/响应头，并剔除逐跳首部
func copyHeaders(dst, src http.Header) {
	for key, values := range src {
		if _, skip := hopHeaders[key]; skip {
			continue
		}
		// 身份头由网关注入，避免客户端伪造
		if key == "X-User-Id" || key == "X-User-Role" || key == "X-Username" {
			continue
		}
		for _, value := range values {
			dst.Add(key, value)
		}
	}
}
