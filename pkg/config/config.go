package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config 结构体定义配置参数
type Config struct {
	RpcEndpoint string `json:"rpc_endpoint"`
	Network     string `json:"network"`
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		RpcEndpoint: "https://sepolia.infura.io/v3/ea33fc8cbc4545d9ac08fba394c5046b",
		Network:     "sepolia",
	}
}

// LoadConfig 从指定路径加载配置文件
func LoadConfig(path string) (*Config, error) {
	// 如果配置文件不存在，创建默认配置
	if _, err := os.Stat(path); os.IsNotExist(err) {
		config := DefaultConfig()
		if err := SaveConfig(path, config); err != nil {
			return nil, fmt.Errorf("创建默认配置文件失败: %v", err)
		}
		return config, nil
	}

	// 读取配置文件
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	// 确保有默认值
	if config.RpcEndpoint == "" {
		config.RpcEndpoint = DefaultConfig().RpcEndpoint
	}
	if config.Network == "" {
		config.Network = DefaultConfig().Network
	}

	return &config, nil
}

// SaveConfig 保存配置到指定路径
func SaveConfig(path string, config *Config) error {
	// 创建目录（如果不存在）
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %v", err)
	}

	// 格式化JSON
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("格式化配置失败: %v", err)
	}

	// 写入文件
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %v", err)
	}

	return nil
}

// GetConfigPath 返回配置文件的默认路径
func GetConfigPath() string {
	// 优先使用当前目录下的配置文件
	localConfig := "./config.json"
	if _, err := os.Stat(localConfig); err == nil {
		return localConfig
	}

	// 如果没有本地配置文件，使用默认路径
	return "./config/config.json"
}