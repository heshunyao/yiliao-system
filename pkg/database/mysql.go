package database

import (
	"fmt"
	"log"
	"os"
	"time"
	"yiliao_system/pkg/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/plugin/dbresolver"
)

// MySQLManager MySQL连接管理器
type MySQLManager struct {
	db     *gorm.DB
	config *config.MySQLConfig
}

// NewMySQL 创建MySQL连接 [citation:4]
func NewMySQL(cfg *config.MySQLConfig) (*MySQLManager, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
		cfg.Charset,
	)

	// 配置GORM日志级别
	logLevel := getLogLevel(cfg.LogLevel)
	slowThreshold := cfg.SlowThreshold
	if slowThreshold == 0 {
		slowThreshold = 200 * time.Millisecond // 默认200ms
	}

	gormConfig := &gorm.Config{
		Logger: logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags),
			logger.Config{
				SlowThreshold:             slowThreshold,
				LogLevel:                  logLevel,
				IgnoreRecordNotFoundError: true,
				Colorful:                  true,
			},
		),
		PrepareStmt:            true, // 预编译SQL，提高性能
		SkipDefaultTransaction: true, // 禁用默认事务，提高性能
	}

	db, err := gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to mysql: %w", err)
	}

	// 获取底层sql.DB
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	// 设置连接池
	sqlDB.SetMaxOpenConns(cfg.MaxConns)
	sqlDB.SetMaxIdleConns(cfg.IdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLife)

	// 验证连接
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping mysql: %w", err)
	}

	return &MySQLManager{
		db:     db,
		config: cfg,
	}, nil
}

// 获取GORM日志级别
func getLogLevel(level string) logger.LogLevel {
	switch level {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "warn":
		return logger.Warn
	case "info":
		return logger.Info
	default:
		return logger.Warn
	}
}

// GetDB 获取GORM DB实例
func (m *MySQLManager) GetDB() *gorm.DB {
	return m.db
}

// Close 关闭连接
func (m *MySQLManager) Close() error {
	sqlDB, err := m.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Transaction 执行事务
func (m *MySQLManager) Transaction(fc func(tx *gorm.DB) error) error {
	return m.db.Transaction(fc)
}

// SetupReadReplica 配置读写分离
func (m *MySQLManager) SetupReadReplica(readDSN string, replicas ...string) error {
	var replicaDialectors []gorm.Dialector
	replicaDialectors = append(replicaDialectors, mysql.Open(readDSN))

	for _, dsn := range replicas {
		replicaDialectors = append(replicaDialectors, mysql.Open(dsn))
	}

	err := m.db.Use(dbresolver.Register(dbresolver.Config{
		Replicas: replicaDialectors,
		Policy:   dbresolver.RandomPolicy{}, // 随机负载均衡
	}))
	return err
}

// HealthCheck 健康检查
func (m *MySQLManager) HealthCheck() error {
	sqlDB, err := m.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

// GetStats 获取连接池统计信息
func (m *MySQLManager) GetStats() map[string]interface{} {
	sqlDB, err := m.db.DB()
	if err != nil {
		return nil
	}
	stats := sqlDB.Stats()
	return map[string]interface{}{
		"max_open_connections": stats.MaxOpenConnections,
		"open_connections":     stats.OpenConnections,
		"in_use":               stats.InUse,
		"idle":                 stats.Idle,
		"wait_count":           stats.WaitCount,
		"wait_duration":        stats.WaitDuration,
		"max_idle_closed":      stats.MaxIdleClosed,
		"max_lifetime_closed":  stats.MaxLifetimeClosed,
	}
}
