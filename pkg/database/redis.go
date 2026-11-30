package database

import (
	"context"
	"fmt"
	"time"
	"yiliao_system/pkg/config"

	"github.com/redis/go-redis/v9"
)

// RedisManager Redis连接管理器 [citation:6][citation:10]
type RedisManager struct {
	client *redis.Client
	config *config.RedisConfig
}

// NewRedis 创建Redis连接 [citation:10]
func NewRedis(cfg *config.RedisConfig) (*RedisManager, error) {
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)

	// 配置Redis选项 [citation:2]
	options := &redis.Options{
		Addr:         addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,     // 连接池大小，默认 runtime.GOMAXPROCS * 10 [citation:2]
		MinIdleConns: cfg.MinIdle,      // 最小空闲连接数
		MaxRetries:   cfg.MaxRetries,   // 最大重试次数
		DialTimeout:  cfg.DialTimeout,  // 连接超时
		ReadTimeout:  cfg.ReadTimeout,  // 读取超时
		WriteTimeout: cfg.WriteTimeout, // 写入超时
		PoolTimeout:  cfg.PoolTimeout,  // 从连接池获取连接的超时时间 [citation:2]
	}

	client := redis.NewClient(options)

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &RedisManager{
		client: client,
		config: cfg,
	}, nil
}

// GetClient 获取Redis客户端
func (m *RedisManager) GetClient() *redis.Client {
	return m.client
}

// Close 关闭连接
func (m *RedisManager) Close() error {
	return m.client.Close()
}

// ==================== 常用操作封装 ====================

// Set 设置键值对
func (m *RedisManager) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return m.client.Set(ctx, key, value, expiration).Err()
}

// Get 获取值
func (m *RedisManager) Get(ctx context.Context, key string) (string, error) {
	return m.client.Get(ctx, key).Result()
}

// Del 删除键
func (m *RedisManager) Del(ctx context.Context, keys ...string) error {
	return m.client.Del(ctx, keys...).Err()
}

// Exists 检查键是否存在
func (m *RedisManager) Exists(ctx context.Context, keys ...string) (bool, error) {
	n, err := m.client.Exists(ctx, keys...).Result()
	return n > 0, err
}

// Expire 设置过期时间
func (m *RedisManager) Expire(ctx context.Context, key string, expiration time.Duration) error {
	return m.client.Expire(ctx, key, expiration).Err()
}

// ==================== 分布式锁 ====================

// TryLock 尝试获取分布式锁 [citation:1]
func (m *RedisManager) TryLock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return m.client.SetNX(ctx, key, "1", ttl).Result()
}

// Unlock 释放锁
func (m *RedisManager) Unlock(ctx context.Context, key string) error {
	return m.client.Del(ctx, key).Err()
}

// ==================== 限流相关 ====================

// Incr 自增
func (m *RedisManager) Incr(ctx context.Context, key string) (int64, error) {
	return m.client.Incr(ctx, key).Result()
}

// IncrBy 自增指定值
func (m *RedisManager) IncrBy(ctx context.Context, key string, value int64) (int64, error) {
	return m.client.IncrBy(ctx, key, value).Result()
}

// ==================== 集合操作 ====================

// SAdd 向集合添加元素
func (m *RedisManager) SAdd(ctx context.Context, key string, members ...interface{}) error {
	return m.client.SAdd(ctx, key, members...).Err()
}

// SMembers 获取集合所有成员
func (m *RedisManager) SMembers(ctx context.Context, key string) ([]string, error) {
	return m.client.SMembers(ctx, key).Result()
}

// ==================== 哈希操作 ====================

// HSet 设置哈希字段
func (m *RedisManager) HSet(ctx context.Context, key string, values ...interface{}) error {
	return m.client.HSet(ctx, key, values...).Err()
}

// HGet 获取哈希字段
func (m *RedisManager) HGet(ctx context.Context, key, field string) (string, error) {
	return m.client.HGet(ctx, key, field).Result()
}

// HGetAll 获取所有哈希字段
func (m *RedisManager) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return m.client.HGetAll(ctx, key).Result()
}

// ==================== 管道操作 ====================

// Pipeline 创建管道，批量发送命令提高性能 [citation:2]
func (m *RedisManager) Pipeline() redis.Pipeliner {
	return m.client.Pipeline()
}

// ==================== 健康检查 ====================

// HealthCheck 健康检查
func (m *RedisManager) HealthCheck(ctx context.Context) error {
	return m.client.Ping(ctx).Err()
}

// GetStats 获取连接池统计信息 [citation:2]
func (m *RedisManager) GetStats() *redis.PoolStats {
	return m.client.PoolStats()
}
