package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	AppName string
	AppPort int
	Debug   bool
}

// LoadConfig 读取配置文件 + 环境变量
func LoadConfig(path string) (*Config, error) {
	v := viper.New()

	v.SetConfigFile(path)
	v.SetConfigType("env")

	// 默认值（可选）
	v.SetDefault("APP_NAME", "default-app")
	v.SetDefault("APP_PORT", 8080)
	v.SetDefault("DEBUG", false)

	// 允许环境变量覆盖
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config failed: %w", err)
	}

	cfg := &Config{
		AppName: v.GetString("APP_NAME"),
		AppPort: v.GetInt("APP_PORT"),
		Debug:   v.GetBool("DEBUG"),
	}

	return cfg, nil
}
