package config

import "time"

// Config 应用配置结构
type Config struct {
	Service struct {
		Name        string `mapstructure:"name"`
		Port        int    `mapstructure:"port"`
		Environment string `mapstructure:"environment"`
	} `mapstructure:"service"`

	MySQL struct {
		Host               string        `mapstructure:"host"`
		Port               int           `mapstructure:"port"`
		Username           string        `mapstructure:"username"`
		Password           string        `mapstructure:"password"`
		Database           string        `mapstructure:"database"`
		Charset            string        `mapstructure:"charset"`
		MaxConnections     int           `mapstructure:"max_connections"`
		MaxIdleConnections int           `mapstructure:"max_idle_connections"`
		MaxLifetime        time.Duration `mapstructure:"max_lifetime"`
	} `mapstructure:"mysql"`

	Redis struct {
		Enabled      bool          `mapstructure:"enabled"`
		Host         string        `mapstructure:"host"`
		Port         int           `mapstructure:"port"`
		Password     string        `mapstructure:"password"`
		DB           int           `mapstructure:"db"`
		PoolSize     int           `mapstructure:"pool_size"`
		MinIdleConns int           `mapstructure:"min_idle_conns"`
		DialTimeout  time.Duration `mapstructure:"dial_timeout"`
		ReadTimeout  time.Duration `mapstructure:"read_timeout"`
		WriteTimeout time.Duration `mapstructure:"write_timeout"`
	} `mapstructure:"redis"`

	Consul struct {
		Enabled           bool   `mapstructure:"enabled"`
		Address           string `mapstructure:"address"`
		ServiceID         string `mapstructure:"service_id"`
		ServiceName       string `mapstructure:"service_name"`
		ServicePort       int    `mapstructure:"service_port"`
		ServiceAddress    string `mapstructure:"service_address"`
		CheckInterval     string `mapstructure:"check_interval"`
		Timeout           string `mapstructure:"timeout"`
	} `mapstructure:"consul"`

	Log struct {
		Level  string `mapstructure:"level"`
		Format string `mapstructure:"format"`
	} `mapstructure:"log"`

	// Services 下游服务静态地址，Consul 不可用时兜底
	Services struct {
		Doctor struct {
			Address string `mapstructure:"address"`
		} `mapstructure:"doctor"`
	} `mapstructure:"services"`
}
