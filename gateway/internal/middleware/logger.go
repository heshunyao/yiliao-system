package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Logger 日志中间件
// 作用：记录每个请求的访问日志，包括路径、方法、耗时、状态码等信息
func Logger(logger *logrus.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 健康检查不记录访问日志，避免 Consul 探测刷屏
		if c.Request.URL.Path == "/health" {
			c.Next()
			return
		}

		// 记录请求开始时间
		start := time.Now()

		// 获取请求基础信息
		path := c.Request.URL.Path         // 请求路径
		method := c.Request.Method         // 请求方法（GET/POST等）
		clientIP := c.ClientIP()           // 客户端IP
		traceID := c.GetString("trace_id") // 从上下文中获取TraceID（链路追踪ID）

		// 继续执行后续中间件或业务逻辑
		c.Next()

		// 请求处理完成后计算耗时
		latency := time.Since(start)

		// 获取响应状态码
		statusCode := c.Writer.Status()

		// 写入日志
		logger.WithFields(logrus.Fields{
			"path":       path,                   // 请求路径
			"method":     method,                 // 请求方法
			"status":     statusCode,             // HTTP状态码
			"latency_ms": latency.Milliseconds(), // 请求耗时（毫秒）
			"client_ip":  clientIP,               // 客户端IP
			"trace_id":   traceID,                // 链路追踪ID
			"size":       c.Writer.Size(),        // 响应体大小（字节）
		}).Info("Request processed")
	}
}

// TraceID 中间件
// 作用：为每个请求生成唯一的 TraceID，用于链路追踪（日志关联）
func TraceID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头中获取 TraceID（如果调用方已传）
		traceID := c.GetHeader("X-Trace-ID")

		// 如果没有传，则自动生成一个
		if traceID == "" {
			traceID = generateTraceID()
		}

		// 存入 Gin 上下文，方便后续中间件/业务使用
		c.Set("trace_id", traceID)

		// 写入响应头，方便前端或调用方获取
		c.Writer.Header().Set("X-Trace-ID", traceID)

		// 继续执行
		c.Next()
	}
}

// generateTraceID 生成唯一追踪ID
// 格式：时间戳 + 随机字符串（例如：20260318103045Ab3XyZ）
func generateTraceID() string {
	return time.Now().Format("20060102150405") + randomString(6)
}

// randomString 生成指定长度的随机字符串
// 注意：这里使用时间作为随机种子，简单实现，适合一般日志追踪
// ⚠️ 如果用于高并发/安全场景，建议改为 crypto/rand 或 uuid
func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	b := make([]byte, n)
	for i := range b {
		// 使用当前时间纳秒作为随机来源（简单实现）
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}
