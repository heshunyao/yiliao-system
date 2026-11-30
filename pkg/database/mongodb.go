package database

import (
	"context"
	"fmt"
	"time"

	"yiliao_system/pkg/config"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDBManager MongoDB连接管理器
type MongoDBManager struct {
	client   *mongo.Client
	database *mongo.Database
	config   *config.MongoDBConfig
}

// NewMongoDB 创建MongoDB连接
func NewMongoDB(cfg *config.MongoDBConfig) (*MongoDBManager, error) {
	// 构建连接字符串
	var uri string
	if cfg.Username != "" && cfg.Password != "" {
		uri = fmt.Sprintf("mongodb://%s:%s@%s:%d/%s?authSource=%s",
			cfg.Username,
			cfg.Password,
			cfg.Host,
			cfg.Port,
			cfg.Database,
			cfg.AuthSource,
		)
	} else {
		uri = fmt.Sprintf("mongodb://%s:%d/%s",
			cfg.Host,
			cfg.Port,
			cfg.Database,
		)
	}

	// 配置连接选项
	options := options.Client().
		ApplyURI(uri).
		SetConnectTimeout(10 * time.Second).
		SetMaxPoolSize(100).
		SetMinPoolSize(10)

	// 创建客户端
	client, err := mongo.Connect(context.Background(), options)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to mongodb: %w", err)
	}

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx, nil); err != nil {
		client.Disconnect(context.Background())
		return nil, fmt.Errorf("failed to ping mongodb: %w", err)
	}

	// 获取数据库
	database := client.Database(cfg.Database)

	return &MongoDBManager{
		client:   client,
		database: database,
		config:   cfg,
	}, nil
}

// GetClient 获取MongoDB客户端
func (m *MongoDBManager) GetClient() *mongo.Client {
	return m.client
}

// GetDatabase 获取数据库
func (m *MongoDBManager) GetDatabase() *mongo.Database {
	return m.database
}

// GetCollection 获取集合
func (m *MongoDBManager) GetCollection(name string) *mongo.Collection {
	return m.database.Collection(name)
}

// Close 关闭连接
func (m *MongoDBManager) Close() error {
	return m.client.Disconnect(context.Background())
}

// HealthCheck 健康检查
func (m *MongoDBManager) HealthCheck(ctx context.Context) error {
	return m.client.Ping(ctx, nil)
}

// ==================== 常用操作封装 ====================

// InsertOne 插入单个文档
func (m *MongoDBManager) InsertOne(ctx context.Context, collection string, document interface{}) (*mongo.InsertOneResult, error) {
	return m.GetCollection(collection).InsertOne(ctx, document)
}

// InsertMany 插入多个文档
func (m *MongoDBManager) InsertMany(ctx context.Context, collection string, documents []interface{}) (*mongo.InsertManyResult, error) {
	return m.GetCollection(collection).InsertMany(ctx, documents)
}

// FindOne 查找单个文档
func (m *MongoDBManager) FindOne(ctx context.Context, collection string, filter interface{}, result interface{}) error {
	return m.GetCollection(collection).FindOne(ctx, filter).Decode(result)
}

// Find 查找多个文档
func (m *MongoDBManager) Find(ctx context.Context, collection string, filter interface{}, result interface{}) error {
	cursor, err := m.GetCollection(collection).Find(ctx, filter)
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)
	return cursor.All(ctx, result)
}

// UpdateOne 更新单个文档
func (m *MongoDBManager) UpdateOne(ctx context.Context, collection string, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
	return m.GetCollection(collection).UpdateOne(ctx, filter, update)
}

// UpdateMany 更新多个文档
func (m *MongoDBManager) UpdateMany(ctx context.Context, collection string, filter interface{}, update interface{}) (*mongo.UpdateResult, error) {
	return m.GetCollection(collection).UpdateMany(ctx, filter, update)
}

// DeleteOne 删除单个文档
func (m *MongoDBManager) DeleteOne(ctx context.Context, collection string, filter interface{}) (*mongo.DeleteResult, error) {
	return m.GetCollection(collection).DeleteOne(ctx, filter)
}

// DeleteMany 删除多个文档
func (m *MongoDBManager) DeleteMany(ctx context.Context, collection string, filter interface{}) (*mongo.DeleteResult, error) {
	return m.GetCollection(collection).DeleteMany(ctx, filter)
}

// CountDocuments 统计文档数量
func (m *MongoDBManager) CountDocuments(ctx context.Context, collection string, filter interface{}) (int64, error) {
	return m.GetCollection(collection).CountDocuments(ctx, filter)
}