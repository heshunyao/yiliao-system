package init

import (
	"fmt"
	"log"
	"sync"

	"yiliao_system/pkg/config"
	"yiliao_system/pkg/database"
	"yiliao_system/pkg/queue"

	"github.com/sirupsen/logrus"
)

// 全局实例
var (
	mysqlManager    *database.MySQLManager
	redisManager    *database.RedisManager
	rabbitMQManager *queue.RabbitMQManager
	mongoManager    *database.MongoDBManager
	consulClient    *database.ConsulClient
	once            sync.Once
)

// InitServices 初始化所有服务
func InitServices(cfg *config.ServicesConfig) error {
	var err error

	once.Do(func() {
		// 初始化 MySQL
		if cfg.MySQL.Host != "" {
			mysqlManager, err = database.NewMySQL(&cfg.MySQL)
			if err != nil {
				log.Printf("MySQL initialization failed: %v", err)
				return
			}
			log.Println("MySQL initialized successfully")
		}

		// 初始化 Redis
		if cfg.Redis.Enabled {
			redisManager, err = database.NewRedis(&cfg.Redis)
			if err != nil {
				log.Printf("Redis initialization failed: %v", err)
				return
			}
			log.Println("Redis initialized successfully")
		}

		// 初始化 RabbitMQ
		if cfg.RabbitMQ.Enabled {
			rabbitURL := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
				cfg.RabbitMQ.Username,
				cfg.RabbitMQ.Password,
				cfg.RabbitMQ.Host,
				cfg.RabbitMQ.Port,
				cfg.RabbitMQ.VHost,
			)
			rabbitMQManager, err = queue.NewRabbitMQ(rabbitURL)
			if err != nil {
				log.Printf("RabbitMQ initialization failed: %v", err)
				return
			}
			log.Println("RabbitMQ initialized successfully")
		}

		// 初始化 MongoDB
		if cfg.MongoDB.Enabled {
			mongoManager, err = database.NewMongoDB(&cfg.MongoDB)
			if err != nil {
				log.Printf("MongoDB initialization failed: %v", err)
				return
			}
			log.Println("MongoDB initialized successfully")
		}

		// 初始化 Consul
		if cfg.Consul.Enabled {
			logger := logrus.New()
			logger.SetLevel(logrus.InfoLevel)
			logger.SetFormatter(&logrus.TextFormatter{
				FullTimestamp: true,
			})
			
			consulClient, err = database.NewConsulClient(cfg.Consul.Address, logger)
			if err != nil {
				log.Printf("Consul initialization failed: %v", err)
				return
			}
			log.Println("Consul initialized successfully")
		}
	})

	return err
}

// GetMySQL 获取MySQL实例
func GetMySQL() *database.MySQLManager {
	return mysqlManager
}

// GetRedis 获取Redis实例
func GetRedis() *database.RedisManager {
	return redisManager
}

// GetRabbitMQ 获取RabbitMQ实例
func GetRabbitMQ() *queue.RabbitMQManager {
	return rabbitMQManager
}

// GetMongoDB 获取MongoDB实例
func GetMongoDB() *database.MongoDBManager {
	return mongoManager
}

// GetConsul 获取Consul客户端实例
func GetConsul() *database.ConsulClient {
	return consulClient
}

// CloseServices 关闭所有服务
func CloseServices() {
	if mysqlManager != nil {
		if err := mysqlManager.Close(); err != nil {
			log.Printf("Error closing MySQL: %v", err)
		}
	}

	if redisManager != nil {
		if err := redisManager.Close(); err != nil {
			log.Printf("Error closing Redis: %v", err)
		}
	}

	if rabbitMQManager != nil {
		if err := rabbitMQManager.Close(); err != nil {
			log.Printf("Error closing RabbitMQ: %v", err)
		}
	}

	if mongoManager != nil {
		if err := mongoManager.Close(); err != nil {
			log.Printf("Error closing MongoDB: %v", err)
		}
	}

	log.Println("All services closed")
}
