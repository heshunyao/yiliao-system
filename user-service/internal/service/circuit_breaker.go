package service

import (
	"context"
	"fmt"
	"time"

	pkginit "yiliao_system/pkg/init"
)

const (
	// 熔断相关常量 - 并发登录限流
	circuitKey          = "circuit:login:concurrency"
	circuitOpenDuration = 3 * time.Second // 熔断开启时间
	maxConcurrentLogins = 50              // 最大并发登录用户数
	circuitThreshold    = 0.8             // 熔断阈值（80%）
)

// CheckCircuitBreaker 检查熔断状态 - 并发登录限流
func CheckCircuitBreaker(username string) (bool, error) {
	redis := pkginit.GetRedis()
	if redis == nil {
		return false, nil // Redis不可用，不进行熔断检查
	}

	ctx := context.Background()

	// 检查熔断是否开启
	circuitOpen, err := redis.Get(ctx, circuitKey)
	if err == nil && circuitOpen == "1" {
		return true, nil // 熔断开启
	}

	// 检查当前并发登录用户数
	currentCount, err := redis.Get(ctx, "login:concurrent:count")
	if err == nil {
		count := 0
		//读取一个整数
		fmt.Sscanf(currentCount, "%d", &count)
		// 如果并发数超过阈值（80%），触发熔断
		if float64(count) >= float64(maxConcurrentLogins)*circuitThreshold {
			// 开启熔断
			redis.Set(ctx, circuitKey, "1", circuitOpenDuration)
			return true, nil
		}
	}

	return false, nil // 熔断关闭
}

// StartLogin 记录登录开始，增加并发计数
func StartLogin(username string) error {
	redis := pkginit.GetRedis()
	if redis == nil {
		return nil // Redis不可用，不记录
	}

	ctx := context.Background()

	// 使用Lua脚本实现原子递增和检查
	luaScript := `
		local count_key = KEYS[1]
		local max_concurrent = tonumber(ARGV[1])
		local circuit_key = ARGV[2]
		local circuit_duration = tonumber(ARGV[3])
		
		-- 递增并发计数
		local count = redis.call('INCR', count_key)
		
		-- 设置过期时间（防止计数器永久存在）
		redis.call('EXPIRE', count_key, 3600)
		
		-- 如果超过最大并发数，开启熔断
		if count > max_concurrent then
			redis.call('SET', circuit_key, '1', 'EX', circuit_duration)
			return 1
		end
		
		return 0
	`

	circuitDurationSec := int64(circuitOpenDuration / time.Second)

	_, err := redis.GetClient().Eval(ctx, luaScript, []string{"login:concurrent:count"},
		maxConcurrentLogins, circuitKey, circuitDurationSec).Result()

	return err
}

// EndLogin 记录登录结束，减少并发计数
func EndLogin(username string) error {
	redis := pkginit.GetRedis()
	if redis == nil {
		return nil // Redis不可用，不记录
	}

	ctx := context.Background()

	// 原子递减并发计数（使用IncrBy实现递减）
	_, err := redis.IncrBy(ctx, "login:concurrent:count", -1)
	return err
}

// ResetCircuitBreaker 重置熔断状态和并发计数
func ResetCircuitBreaker(username string) error {
	redis := pkginit.GetRedis()
	if redis == nil {
		return nil // Redis不可用，不重置熔断
	}

	ctx := context.Background()

	// 删除熔断标记
	pipe := redis.Pipeline()
	pipe.Del(ctx, circuitKey)
	// 重置并发计数为0
	pipe.Set(ctx, "login:concurrent:count", "0", 3600*time.Second)
	_, err := pipe.Exec(ctx)

	return err
}
