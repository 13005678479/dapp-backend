# DApp Backend Makefile

.PHONY: build run test clean deps

# 默认目标
all: deps build

# 安装依赖
deps:
	go mod tidy

# 构建所有二进制文件
build: deps
	@echo "Building binaries..."
	go build -o bin/api ./cmd/api/main.go
	go build -o bin/query ./cmd/query/main.go
	@echo "Build completed!"

# 运行 API 服务器
run: build
	@echo "Starting API server..."
	./bin/api

# 运行测试
test:
	@echo "Running tests..."
	go test ./... -v

# 清理构建文件
clean:
	@echo "Cleaning build files..."
	rm -rf bin/

# 快速查询测试
query-test:
	@echo "Running query test..."
	go run ./cmd/query/main.go https://sepolia.infura.io/v3/ea33fc8cbc4545d9ac08fba394c5046b

# 快速启动（无需配置环境变量）
run-quick: deps
	@echo "Quick starting API server..."
	ETH_RPC_ENDPOINT=https://sepolia.infura.io/v3/ea33fc8cbc4545d9ac08fba394c5046b SERVER_PORT=8080 go run ./cmd/api/main.go

# 直接运行 API 服务器（无需构建）
run-dev: deps
	@echo "Starting development server..."
	go run ./cmd/api/main.go

# 快速启动（无需配置环境变量）
run-quick: deps
	@echo "Quick starting API server..."
	ETH_RPC_ENDPOINT=https://sepolia.infura.io/v3/ea33fc8cbc4545d9ac08fba394c5046b SERVER_PORT=8080 go run ./cmd/api/main.go

# 直接运行 API 服务器（无需构建）
run-dev: deps
	@echo "Starting development server..."
	go run ./cmd/api/main.go

# Docker 构建
docker-build:
	@echo "Building Docker image..."
	docker build -t dapp-backend .

# Docker 运行
docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 dapp-backend