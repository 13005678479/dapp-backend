package main

import (
	"log"

	"dapp-backend/internal/api"
	"dapp-backend/pkg/config"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 创建并启动 API 服务器
	server := api.NewServer(cfg)
	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}