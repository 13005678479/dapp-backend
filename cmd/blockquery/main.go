package main

import (
	"context"
	"fmt"
	"math/big"

	"dapp-backend/pkg/logger"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

// queryBlockInfo 查询区块信息
func queryBlockInfo(client *ethclient.Client, logger *logger.Logger, blockNumber *big.Int) (*types.Block, error) {
	logger.Section("查询完整区块信息")
	
	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		return nil, fmt.Errorf("获取区块信息失败: %v", err)
	}

	logger.Result("区块号", block.Number().Uint64())
	logger.Result("时间戳", block.Time())
	logger.Result("难度", block.Difficulty().Uint64())
	logger.Result("哈希", block.Hash().Hex())
	txCount := len(block.Transactions())
	logger.Result("交易数量", txCount)
	logger.Separator()

	return block, nil
}

// queryTransactionInfo 查询交易详细信息
func queryTransactionInfo(client *ethclient.Client, logger *logger.Logger, block *types.Block, chainID *big.Int) {
	txCount := len(block.Transactions())
	if txCount == 0 {
		logger.Info("该区块没有交易")
		return
	}

	logger.Info("开始查询交易详细信息...")
	
	// 显示前3笔交易的详细信息
	maxDisplay := 3
	if txCount < maxDisplay {
		maxDisplay = txCount
	}

	for i := 0; i < maxDisplay; i++ {
		tx := block.Transactions()[i]
		logger.Info("交易 %d/%d", i+1, maxDisplay)
		
		// 显示交易基本信息
		logger.Result("  哈希", tx.Hash().Hex())
		logger.Result("  金额", tx.Value().String())
		logger.Result("  Gas限制", tx.Gas())
		logger.Result("  Gas价格", tx.GasPrice().Uint64())
		logger.Result("  Nonce", tx.Nonce())
		
		// 解析数据
		if len(tx.Data()) > 0 {
			logger.Result("  数据长度", len(tx.Data()))
		} else {
			logger.Result("  数据", "空")
		}

		// 收款地址
		if tx.To() != nil {
			logger.Result("  收款地址", tx.To().Hex())
		} else {
			logger.Result("  收款地址", "合约创建")
		}

		// 获取发送方地址
		if sender, err := types.Sender(types.NewEIP155Signer(chainID), tx); err == nil {
			logger.Result("  发送方", sender.Hex())
		} else {
			logger.Error("  获取发送方失败: %v", err)
		}

		// 查询交易收据
		queryTransactionReceipt(client, logger, tx.Hash())
		logger.Separator()
	}

	if txCount > maxDisplay {
		logger.Info("还有 %d 笔交易未显示...", txCount-maxDisplay)
	}
}

// queryTransactionReceipt 查询交易收据
func queryTransactionReceipt(client *ethclient.Client, logger *logger.Logger, txHash types.Hash) {
	receipt, err := client.TransactionReceipt(context.Background(), txHash)
	if err != nil {
		logger.Error("  获取交易收据失败: %v", err)
		return
	}

	status := "成功"
	if receipt.Status == 0 {
		status = "失败"
	}
	logger.Result("  状态", fmt.Sprintf("%s (%d)", status, receipt.Status))
	logger.Result("  Gas使用量", receipt.GasUsed)
	logger.Result("  日志数量", len(receipt.Logs))
}

// queryLatestBlockHeader 查询最新区块头
func queryLatestBlockHeader(client *ethclient.Client, logger *logger.Logger) (*types.Header, error) {
	logger.Section("查询最新区块头")
	
	header, err := client.HeaderByNumber(context.Background(), nil)
	if err != nil {
		return nil, fmt.Errorf("获取最新区块头失败: %v", err)
	}

	logger.Result("区块号", header.Number.String())
	logger.Result("时间戳", header.Time)
	logger.Result("难度", header.Difficulty.Uint64())
	logger.Result("哈希", header.Hash().Hex())
	logger.Separator()

	return header, nil
}

// queryTransactionByBlockMethod 使用TransactionInBlock方式查询交易
func queryTransactionByBlockMethod(client *ethclient.Client, logger *logger.Logger, blockHash types.Hash) {
	logger.Section("使用TransactionInBlock方式查询交易")
	
	count, err := client.TransactionCount(context.Background(), blockHash)
	if err != nil {
		logger.Error("获取交易数量失败: %v", err)
		return
	}
	logger.Result("区块交易数量", count)

	if count > 0 {
		logger.Info("显示第一笔交易哈希:")
		tx, err := client.TransactionInBlock(context.Background(), blockHash, 0)
		if err != nil {
			logger.Error("获取交易失败: %v", err)
		} else {
			logger.Result("第一笔交易哈希", tx.Hash().Hex())
		}

		// 使用TransactionByHash查询具体交易
		logger.Info("使用TransactionByHash查询:")
		txByHash, isPending, err := client.TransactionByHash(context.Background(), tx.Hash())
		if err != nil {
			logger.Error("获取交易失败: %v", err)
		} else {
			logger.Result("哈希", txByHash.Hash().Hex())
			logger.Result("是否待处理", isPending)
		}
	}
}

func main() {
	// 创建专用日志实例
	logger := logger.NewLogger("BlockQuery")

	logger.Banner("区块查询工具")
	logger.Info("连接到以太坊节点...")

	// 以太坊测试网络RPC端点
	rpcEndpoint := "https://sepolia.infura.io/v3/ea33fc8cbc4545d9ac08fba394c5046b"
	logger.Info("RPC端点: %s", rpcEndpoint)
	logger.Separator()

	// 连接以太坊客户端
	client, err := ethclient.Dial(rpcEndpoint)
	if err != nil {
		logger.Fatal("无法连接到以太坊客户端: %v", err)
	}
	defer client.Close()

	logger.Success("以太坊客户端连接成功")

	// 获取链ID
	chainID, err := client.ChainID(context.Background())
	if err != nil {
		logger.Fatal("获取链ID失败: %v", err)
	}
	logger.Result("链ID", chainID)

	// 1. 查询最新区块头
	header, err := queryLatestBlockHeader(client, logger)
	if err != nil {
		logger.Fatal(err.Error())
	}

	// 2. 查询指定区块的完整信息
	blockNumber := big.NewInt(5671744)
	block, err := queryBlockInfo(client, logger, blockNumber)
	if err != nil {
		logger.Fatal(err.Error())
	}

	// 3. 查询区块中的交易信息
	queryTransactionInfo(client, logger, block, chainID)

	// 4. 使用TransactionInBlock方式查询交易
	queryTransactionByBlockMethod(client, logger, block.Hash())

	logger.Success("区块查询完成")
	logger.Banner("查询完成")
}