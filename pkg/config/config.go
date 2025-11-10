package config

import (
	"os"
)

// Config 应用配置结构体
type Config struct {
	// 以太坊客户端配置
	Ethereum struct {
		RPCEndpoint string
	}
	// 服务器配置
	Server struct {
		Port string
	}
}

// Load 加载配置，优先从环境变量读取，否则使用默认值
func Load() (*Config, error) {
	cfg := &Config{}

	// 以太坊配置
	cfg.Ethereum.RPCEndpoint = getEnv("ETH_RPC_ENDPOINT", "https://sepolia.infura.io/v3/ea33fc8cbc4545d9ac08fba394c5046b")

	// 服务器配置
	cfg.Server.Port = getEnv("SERVER_PORT", "8080")

	return cfg, nil
}

// getEnv 从环境变量获取值，如果不存在则使用默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}