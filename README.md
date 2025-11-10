# DApp Backend

一个规范化的以太坊 DApp 后端项目，提供区块查询 API 服务。

## 项目结构

```
dapp-backend/
├── cmd/                    # 应用程序入口
│   ├── api/               # API 服务器入口
│   │   └── main.go
│   └── query/             # 命令行查询工具
│       └── main.go
├── internal/              # 私有应用代码
│   └── api/               # API 服务器实现
│       └── server.go
├── pkg/                   # 可复用的包
│   ├── config/            # 配置管理
│   │   └── config.go
│   └── ethereum/          # 以太坊客户端封装
│       └── client.go
├── .gitignore             # Git 忽略规则
├── go.mod                 # Go 模块定义
├── go.sum                # 依赖校验文件
├── Makefile              # 构建和运行脚本
├── .env.example          # 环境变量示例
└── README.md             # 项目文档
```

## 功能特性

- ✅ 查询最新区块信息
- ✅ 根据区块号查询特定区块
- ✅ 获取区块交易数量
- ✅ RESTful API 接口
- ✅ 环境变量配置管理
- ✅ 健康检查端点

## 🚀 快速启动

### 立即开始（1分钟快速上手）

1. **安装依赖**
```bash
make deps
```

2. **运行项目（无需配置环境变量）**
```bash
make run-quick
```

3. **测试 API（新开终端）**
```bash
curl http://localhost:8080/health
curl http://localhost:8080/block/latest
```

### 完整配置流程

#### 环境要求

- Go 1.25+ 
- 以太坊 RPC 端点（默认使用 Sepolia 测试网络）

#### 详细安装步骤

1. **克隆项目**
```bash
git clone <repository-url>
cd dapp-backend
```

2. **安装依赖**
```bash
make deps
```

3. **构建项目**
```bash
make build
```

4. **配置环境变量**
```bash
cp .env.example .env
# 编辑 .env 文件，配置你的 RPC 端点
```

5. **运行 API 服务器**
```bash
make run
```

6. **快速测试查询功能**
```bash
make query-test
```

### 环境变量配置

复制环境变量示例文件：
```bash
cp .env.example .env
```

编辑 `.env` 文件配置你的 RPC 端点：
```bash
ETH_RPC_ENDPOINT=https://sepolia.infura.io/v3/your-project-id
SERVER_PORT=8080
```

## API 接口

### 健康检查
```http
GET /health
```

**响应示例：**
```json
{
  "status": "healthy",
  "service": "dapp-backend",
  "endpoint": "https://sepolia.infura.io/v3/...",
  "timestamp": "now"
}
```

### 获取最新区块
```http
GET /block/latest
```

**响应示例：**
```json
{
  "number": 5671744,
  "timestamp": 1712798400,
  "difficulty": 0,
  "hash": "0xae713dea1419ac72b928ebe6ba9915cd4fc1ef125a606f90f5e783c47cb1a4b5",
  "tx_count": 70
}
```

### 根据区块号查询
```http
GET /block/{blockNumber}
```

**示例：**
```http
GET /block/5671744
```

## 命令行工具

项目包含一个命令行查询工具，可以直接测试以太坊连接：

```bash
# 使用构建好的二进制文件
./bin/query https://sepolia.infura.io/v3/your-project-id

# 或者直接运行
cd cmd/query
go run main.go https://sepolia.infura.io/v3/your-project-id
```

## 开发

### 目录结构说明

- `cmd/`: 应用程序的入口点，每个子目录对应一个可执行程序
- `internal/`: 私有应用代码，不允许外部包导入
- `pkg/`: 可复用的库代码，可以被外部项目导入

### 添加新功能

1. 在 `pkg/` 中添加可复用的组件
2. 在 `internal/` 中添加应用特定的逻辑
3. 在 `cmd/` 中添加新的命令行工具

### 测试

运行测试：
```bash
make test
```

## 部署

### Docker 部署

```bash
# 构建 Docker 镜像
make docker-build

# 运行 Docker 容器
make docker-run
```

### 生产环境配置

1. 设置合适的环境变量
2. 使用反向代理（如 Nginx）
3. 配置 SSL/TLS 证书
4. 设置监控和日志

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！