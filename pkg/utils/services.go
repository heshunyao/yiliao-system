package utils

import (
	"context"
	"encoding/json"
	"time"

	"yiliao_system/pkg/database"
	"yiliao_system/pkg/queue"
)

// ==================== Redis 常用工具函数 ====================

// SetWithExpiration 设置带过期时间的键值对
func SetWithExpiration(redis *database.RedisManager, key string, value interface{}, expiration time.Duration) error {
	ctx := context.Background()
	jsonValue, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return redis.Set(ctx, key, jsonValue, expiration)
}

// GetAndUnmarshal 获取并反序列化值
func GetAndUnmarshal(redis *database.RedisManager, key string, dest interface{}) error {
	ctx := context.Background()
	value, err := redis.Get(ctx, key)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(value), dest)
}

// GenerateCacheKey 生成缓存键
func GenerateCacheKey(prefix string, id interface{}) string {
	return prefix + "_" + toString(id)
}

// ==================== RabbitMQ 常用工具函数 ====================

// PublishEvent 发布事件
func PublishEvent(rabbitmq *queue.RabbitMQManager, exchange, routingKey string, event interface{}) error {
	return rabbitmq.PublishJSON(exchange, routingKey, event)
}

// PublishDelayedEvent 发布延迟事件
func PublishDelayedEvent(rabbitmq *queue.RabbitMQManager, exchange, routingKey string, event interface{}, delay time.Duration) error {
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return rabbitmq.PublishDelayed(exchange, routingKey, body, delay)
}

// ==================== 通用工具函数 ====================

// toString 转换为字符串
func toString(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case int:
		return string(rune(val))
	case int64:
		return string(rune(val))
	default:
		jsonValue, _ := json.Marshal(v)
		return string(jsonValue)
	}
}