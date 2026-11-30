package config

import "time"

// MySQLConfig MySQL配置
type MySQLConfig struct {
	Host          string        `mapstructure:"host" json:"host"`
	Port          int           `mapstructure:"port" json:"port"`
	Username      string        `mapstructure:"username" json:"username"`
	Password      string        `mapstructure:"password" json:"-"`
	Database      string        `mapstructure:"database" json:"database"`
	Charset       string        `mapstructure:"charset" json:"charset"`
	MaxConns      int           `mapstructure:"max_conns" json:"max_conns"`           // 最大连接数
	IdleConns     int           `mapstructure:"idle_conns" json:"idle_conns"`         // 最大空闲连接数
	ConnMaxLife   time.Duration `mapstructure:"conn_max_life" json:"conn_max_life"`   // 连接最大生命周期
	LogLevel      string        `mapstructure:"log_level" json:"log_level"`           // GORM日志级别 (silent/error/warn/info)
	SlowThreshold time.Duration `mapstructure:"slow_threshold" json:"slow_threshold"` // 慢SQL阈值
}

// RedisConfig Redis配置
type RedisConfig struct {
	Enabled      bool          `mapstructure:"enabled" json:"enabled"`
	Host         string        `mapstructure:"host" json:"host"`
	Port         int           `mapstructure:"port" json:"port"`
	Password     string        `mapstructure:"password" json:"-"`
	DB           int           `mapstructure:"db" json:"db"`
	PoolSize     int           `mapstructure:"pool_size" json:"pool_size"`         // 连接池大小 [citation:2]
	MinIdle      int           `mapstructure:"min_idle" json:"min_idle"`           // 最小空闲连接数
	MaxRetries   int           `mapstructure:"max_retries" json:"max_retries"`     // 最大重试次数
	DialTimeout  time.Duration `mapstructure:"dial_timeout" json:"dial_timeout"`   // 连接超时
	ReadTimeout  time.Duration `mapstructure:"read_timeout" json:"read_timeout"`   // 读取超时
	WriteTimeout time.Duration `mapstructure:"write_timeout" json:"write_timeout"` // 写入超时
	PoolTimeout  time.Duration `mapstructure:"pool_timeout" json:"pool_timeout"`   // 从连接池获取连接的超时时间 [citation:2]
}

// RabbitMQConfig RabbitMQ配置
type RabbitMQConfig struct {
	Enabled           bool          `mapstructure:"enabled" json:"enabled"`
	Host              string        `mapstructure:"host" json:"host"`
	Port              int           `mapstructure:"port" json:"port"`
	Username          string        `mapstructure:"username" json:"username"`
	Password          string        `mapstructure:"password" json:"-"`
	VHost             string        `mapstructure:"vhost" json:"vhost"`
	Heartbeat         int           `mapstructure:"heartbeat" json:"heartbeat"`
	PrefetchCount     int           `mapstructure:"prefetch_count" json:"prefetch_count"`
	MaxRetries        int           `mapstructure:"max_retries" json:"max_retries"`
	ConnectionTimeout time.Duration `mapstructure:"connection_timeout" json:"connection_timeout"`
}

// MongoDBConfig MongoDB配置
type MongoDBConfig struct {
	Enabled    bool   `mapstructure:"enabled" json:"enabled"`
	Host       string `mapstructure:"host" json:"host"`
	Port       int    `mapstructure:"port" json:"port"`
	Username   string `mapstructure:"username" json:"username"`
	Password   string `mapstructure:"password" json:"-"`
	Database   string `mapstructure:"database" json:"database"`
	AuthSource string `mapstructure:"auth_source" json:"auth_source"`
}

// ElasticsearchConfig Elasticsearch配置 [citation:1][citation:3]
type ElasticsearchConfig struct {
	Addresses    []string      `mapstructure:"addresses" json:"addresses"`         // ES节点地址列表
	Username     string        `mapstructure:"username" json:"username"`           // 用户名
	Password     string        `mapstructure:"password" json:"-"`                  // 密码
	CloudID      string        `mapstructure:"cloud_id" json:"cloud_id"`           // Elastic Cloud ID [citation:7]
	APIKey       string        `mapstructure:"api_key" json:"-"`                   // API密钥
	MaxRetries   int           `mapstructure:"max_retries" json:"max_retries"`     // 最大重试次数
	RetryBackoff time.Duration `mapstructure:"retry_backoff" json:"retry_backoff"` // 重试退避时间
	EnableRetry  bool          `mapstructure:"enable_retry" json:"enable_retry"`   // 是否启用重试
	DisableSniff bool          `mapstructure:"disable_sniff" json:"disable_sniff"` // 是否禁用节点嗅探
	Timeout      time.Duration `mapstructure:"timeout" json:"timeout"`             // HTTP请求超时
}

// ServicesConfig 服务配置
type ServicesConfig struct {
	Redis    RedisConfig         `mapstructure:"redis" json:"redis"`
	RabbitMQ RabbitMQConfig      `mapstructure:"rabbitmq" json:"rabbitmq"`
	MySQL    MySQLConfig         `mapstructure:"mysql" json:"mysql"`
	MongoDB  MongoDBConfig       `mapstructure:"mongodb" json:"mongodb"`
	Elastic  ElasticsearchConfig `mapstructure:"elasticsearch" json:"elasticsearch"`
	Consul   Consul              `mapstructure:"consul" json:"consul"`
	Log      Log                 `mapstructure:"log" json:"log"`
	Timeout  TimeoutConfig       `mapstructure:"timeout" json:"timeout"`
	Route    RouteServices       `mapstructure:"services" json:"services"`
}

type Consul struct {
	Enabled        bool   `mapstructure:"enabled"`
	Address        string `mapstructure:"address"`
	ServiceID      string `mapstructure:"service_id"`
	ServiceName    string `mapstructure:"service_name"`
	ServicePort    int    `mapstructure:"service_port"`
	ServiceAddress string `mapstructure:"service_address"`
	CheckInterval  string `mapstructure:"check_interval"`
	Timeout        string `mapstructure:"timeout"`
}

type Log struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

type TimeoutConfig struct {
	Read  time.Duration `mapstructure:"read"`
	Write time.Duration `mapstructure:"write"`
	Idle  time.Duration `mapstructure:"idle"`
}

type RouteConfig struct {
	Name    string        `mapstructure:"name"`
	Enabled bool          `mapstructure:"enabled"`
	Address string        `mapstructure:"address"`
	Timeout time.Duration `mapstructure:"timeout"`
	Retries int           `mapstructure:"retries"`
	Paths   []string      `mapstructure:"paths"`
}

type RouteServices struct {
	User         RouteConfig `mapstructure:"user"`
	Doctor       RouteConfig `mapstructure:"doctor"`
	Department   RouteConfig `mapstructure:"department"`
	Visit        RouteConfig `mapstructure:"visit"`
	Prescription RouteConfig `mapstructure:"prescription"`
	Order        RouteConfig `mapstructure:"order"`
	Payment      RouteConfig `mapstructure:"payment"`
	Live         RouteConfig `mapstructure:"live"`
}

// List 返回所有已配置的下游服务，便于网关统一遍历（健康检查、日志等）
func (r RouteServices) List() []RouteConfig {
	return []RouteConfig{
		r.User,
		r.Doctor,
		r.Department,
		r.Visit,
		r.Prescription,
		r.Order,
		r.Payment,
		r.Live,
	}
}
