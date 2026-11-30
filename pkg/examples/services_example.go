package examples

import (
	"context"
	"log"
	"time"

	"yiliao_system/pkg/config"
	pkginit "yiliao_system/pkg/init"
	"yiliao_system/pkg/utils"
)

// Example 使用示例
func Example() {
	// 1. 准备配置
	cfg := &config.ServicesConfig{
		Redis: config.RedisConfig{
			Enabled:      true,
			Host:         "192.168.1.249",
			Port:         26379,
			Password:     "zakj0327",
			DB:           4,
			PoolSize:     50,
			MinIdle:      10,
			MaxRetries:   3,
			DialTimeout:  5 * time.Second,
			ReadTimeout:  3 * time.Second,
			WriteTimeout: 3 * time.Second,
			PoolTimeout:  5 * time.Second,
		},
		RabbitMQ: config.RabbitMQConfig{
			Enabled:           true,
			Host:              "192.168.1.249",
			Port:              5672,
			Username:          "admin",
			Password:          "admin123",
			VHost:             "my_vhost",
			Heartbeat:         60,
			PrefetchCount:     10,
			MaxRetries:        3,
			ConnectionTimeout: 10 * time.Second,
		},
		MongoDB: config.MongoDBConfig{
			Enabled:    true,
			Host:       "192.168.1.249",
			Port:       27017,
			Username:   "mongo",
			Password:   "mongo",
			Database:   "test",
			AuthSource: "admin",
		},
	}

	// 2. 初始化服务
	err := pkginit.InitServices(cfg)
	if err != nil {
		log.Fatalf("初始化服务失败: %v", err)
	}
	defer pkginit.CloseServices()

	// 3. 使用 Redis
	redis := pkginit.GetRedis()
	if redis != nil {
		// 设置缓存
		cacheKey := utils.GenerateCacheKey("user", 123)
		userInfo := map[string]interface{}{
			"id":   123,
			"name": "张三",
			"age":  30,
		}
		err := utils.SetWithExpiration(redis, cacheKey, userInfo, 1*time.Hour)
		if err != nil {
			log.Printf("设置缓存失败: %v", err)
		} else {
			log.Println("设置缓存成功")
		}

		// 获取缓存
		var cachedUser map[string]interface{}
		err = utils.GetAndUnmarshal(redis, cacheKey, &cachedUser)
		if err != nil {
			log.Printf("获取缓存失败: %v", err)
		} else {
			log.Printf("获取缓存成功: %v", cachedUser)
		}

		// 健康检查
		ctx := context.Background()
		err = redis.HealthCheck(ctx)
		if err != nil {
			log.Printf("Redis 健康检查失败: %v", err)
		} else {
			log.Println("Redis 健康检查成功")
		}
	}

	// 4. 使用 RabbitMQ
	rabbitmq := pkginit.GetRabbitMQ()
	if rabbitmq != nil {
		// 定义事件
		event := map[string]interface{}{
			"type":      "user_registered",
			"user_id":   123,
			"timestamp": time.Now(),
		}

		// 发布事件
		err := utils.PublishEvent(rabbitmq, "events", "user.registered", event)
		if err != nil {
			log.Printf("发布事件失败: %v", err)
		} else {
			log.Println("发布事件成功")
		}

		// 发布延迟事件
		err = utils.PublishDelayedEvent(rabbitmq, "events", "user.welcome", event, 5*time.Minute)
		if err != nil {
			log.Printf("发布延迟事件失败: %v", err)
		} else {
			log.Println("发布延迟事件成功")
		}

		// 消费消息
		err = rabbitmq.Consume(
			"user_events",
			"events",
			"user.*",
			func(body []byte) error {
				log.Printf("收到消息: %s", body)
				return nil
			},
			10,
		)
		if err != nil {
			log.Printf("创建消费者失败: %v", err)
		} else {
			log.Println("创建消费者成功")
		}
	}

	// 5. 使用 MongoDB
	mongo := pkginit.GetMongoDB()
	if mongo != nil {
		ctx := context.Background()

		// 插入文档
		user := map[string]interface{}{
			"_id":    123,
			"name":   "张三",
			"age":    30,
			"email":  "zhangsan@example.com",
			"createAt": time.Now(),
		}
		_, err := mongo.InsertOne(ctx, "users", user)
		if err != nil {
			log.Printf("插入文档失败: %v", err)
		} else {
			log.Println("插入文档成功")
		}

		// 查询文档
		var foundUser map[string]interface{}
		err = mongo.FindOne(ctx, "users", map[string]interface{}{"_id": 123}, &foundUser)
		if err != nil {
			log.Printf("查询文档失败: %v", err)
		} else {
			log.Printf("查询文档成功: %v", foundUser)
		}

		// 更新文档
		_, err = mongo.UpdateOne(ctx, "users", 
			map[string]interface{}{"_id": 123}, 
			map[string]interface{}{"$set": map[string]interface{}{"age": 31}},
		)
		if err != nil {
			log.Printf("更新文档失败: %v", err)
		} else {
			log.Println("更新文档成功")
		}

		// 健康检查
		err = mongo.HealthCheck(ctx)
		if err != nil {
			log.Printf("MongoDB 健康检查失败: %v", err)
		} else {
			log.Println("MongoDB 健康检查成功")
		}
	}

	log.Println("示例执行完成")
}