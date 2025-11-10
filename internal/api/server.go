package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"dapp-backend/pkg/config"
	"dapp-backend/pkg/ethereum"
)

// Server HTTP 服务器结构体
type Server struct {
	config *config.Config
	eth    *ethereum.Client
}

// NewServer 创建新的服务器实例
func NewServer(cfg *config.Config) *Server {
	ethClient, err := ethereum.NewClient(cfg.Ethereum.RPCEndpoint)
	if err != nil {
		log.Fatalf("Failed to create Ethereum client: %v", err)
	}

	// 检查以太坊客户端连接
	if err := ethClient.HealthCheck(); err != nil {
		log.Fatalf("Ethereum client health check failed: %v", err)
	}

	return &Server{
		config: cfg,
		eth:    ethClient,
	}
}

// Start 启动 HTTP 服务器
func (s *Server) Start() error {
	// 注册路由
	http.HandleFunc("/", s.healthHandler)
	http.HandleFunc("/health", s.healthHandler)
	http.HandleFunc("/block/latest", s.getLatestBlockHandler)
	http.HandleFunc("/block/", s.getBlockByNumberHandler)

	addr := fmt.Sprintf(":%s", s.config.Server.Port)
	log.Printf("Starting server on %s", addr)
	log.Printf("Ethereum RPC endpoint: %s", s.config.Ethereum.RPCEndpoint)

	return http.ListenAndServe(addr, nil)
}

// JSON 响应包装器
func (s *Server) jsonResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode JSON response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// 健康检查处理器
func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	response := map[string]interface{}{
		"status":    "healthy",
		"service":   "dapp-backend",
		"endpoint":  s.config.Ethereum.RPCEndpoint,
		"timestamp": "now",
	}
	s.jsonResponse(w, response, http.StatusOK)
}

// 获取最新区块处理器
func (s *Server) getLatestBlockHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	block, err := s.eth.GetLatestBlock()
	if err != nil {
		log.Printf("Failed to get latest block: %v", err)
		http.Error(w, "Failed to get latest block", http.StatusInternalServerError)
		return
	}

	s.jsonResponse(w, block, http.StatusOK)
}

// 根据区块号获取区块处理器
func (s *Server) getBlockByNumberHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 从 URL 路径中提取区块号
	blockNumberStr := r.URL.Path[len("/block/"):]
	if blockNumberStr == "" {
		http.Error(w, "Block number is required", http.StatusBadRequest)
		return
	}

	blockNumber, err := strconv.ParseUint(blockNumberStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid block number", http.StatusBadRequest)
		return
	}

	block, err := s.eth.GetBlockByNumber(blockNumber)
	if err != nil {
		log.Printf("Failed to get block %d: %v", blockNumber, err)
		http.Error(w, "Failed to get block", http.StatusInternalServerError)
		return
	}

	s.jsonResponse(w, block, http.StatusOK)
}