package config

import (
	"log"

	pkgconfig "yiliao_system/pkg/config"

	"github.com/spf13/viper"
)

// LoadConfig 加载网关配置
// 网关只依赖 pkg/config 中的通用配置结构，避免重复定义
func LoadConfig() *pkgconfig.ServicesConfig {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}

	var cfg pkgconfig.ServicesConfig
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("Failed to unmarshal config: %v", err)
	}

	return &cfg
}
