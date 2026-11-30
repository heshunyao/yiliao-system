package config

import "time"

// Config 直播服务配置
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

	Log struct {
		Level  string `mapstructure:"level"`
		Format string `mapstructure:"format"`
	} `mapstructure:"log"`

	Live struct {
		PushHost  string `mapstructure:"push_host"`
		MediaHost string `mapstructure:"media_host"`
		RTMPPort  int    `mapstructure:"rtmp_port"`
		HTTPPort  int    `mapstructure:"http_port"`
		App       string `mapstructure:"app"`
		// 媒体服务器类型：srs（Docker 部署）/ mediamtx（本地单文件，无需 Docker）
		MediaMode string `mapstructure:"media_mode"`
		Recording struct {
			Enabled bool `mapstructure:"enabled"`
			// 录制文件存放目录，同时作为本地模拟 OSS 的存储根目录
			StorageDir string `mapstructure:"storage_dir"`
			// 录制文件对外访问地址前缀，例如 http://127.0.0.1:9000
			PublicBaseURL string `mapstructure:"public_base_url"`
			FFmpegPath    string `mapstructure:"ffmpeg_path"`
		} `mapstructure:"recording"`
	} `mapstructure:"live"`
}
