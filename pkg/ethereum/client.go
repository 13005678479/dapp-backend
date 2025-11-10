package ethereum

import (
	"context"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/ethclient"
)

// Client 以太坊客户端包装器
type Client struct {
	*ethclient.Client
	rpcEndpoint string
}

// NewClient 创建新的以太坊客户端
func NewClient(rpcEndpoint string) (*Client, error) {
	client, err := ethclient.Dial(rpcEndpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum client: %w", err)
	}

	return &Client{
		Client:      client,
		rpcEndpoint: rpcEndpoint,
	}, nil
}

// BlockInfo 区块信息结构体
type BlockInfo struct {
	Number      uint64 `json:"number"`
	Timestamp   uint64 `json:"timestamp"`
	Difficulty  uint64 `json:"difficulty"`
	Hash        string `json:"hash"`
	TxCount     int    `json:"tx_count"`
}

// GetLatestBlock 获取最新区块信息
func (c *Client) GetLatestBlock() (*BlockInfo, error) {
	// 获取最新区块头
	header, err := c.HeaderByNumber(context.Background(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest block header: %w", err)
	}

	// 获取完整区块信息
	block, err := c.BlockByNumber(context.Background(), header.Number)
	if err != nil {
		return nil, fmt.Errorf("failed to get block by number: %w", err)
	}

	return &BlockInfo{
		Number:     header.Number.Uint64(),
		Timestamp:  header.Time,
		Difficulty: header.Difficulty.Uint64(),
		Hash:       header.Hash().Hex(),
		TxCount:    len(block.Transactions()),
	}, nil
}

// GetBlockByNumber 根据区块号获取区块信息
func (c *Client) GetBlockByNumber(blockNumber uint64) (*BlockInfo, error) {
	block, err := c.BlockByNumber(context.Background(), big.NewInt(int64(blockNumber)))
	if err != nil {
		return nil, fmt.Errorf("failed to get block %d: %w", blockNumber, err)
	}

	return &BlockInfo{
		Number:     block.Number().Uint64(),
		Timestamp:  block.Time(),
		Difficulty: block.Difficulty().Uint64(),
		Hash:       block.Hash().Hex(),
		TxCount:    len(block.Transactions()),
	}, nil
}

// GetTransactionCount 获取区块的交易数量
func (c *Client) GetTransactionCount(blockHash string) (uint, error) {
	hash := new(big.Int).SetBytes([]byte(blockHash))
	count, err := c.TransactionCount(context.Background(), hash)
	if err != nil {
		return 0, fmt.Errorf("failed to get transaction count: %w", err)
	}

	return count, nil
}

// HealthCheck 检查以太坊客户端连接状态
func (c *Client) HealthCheck() error {
	_, err := c.HeaderByNumber(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("ethereum client health check failed: %w", err)
	}
	log.Printf("Ethereum client connected successfully to %s", c.rpcEndpoint)
	return nil
}