package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: query <rpc-endpoint>")
		fmt.Println("Example: query https://sepolia.infura.io/v3/ea33fc8cbc4545d9ac08fba394c5046b")
		os.Exit(1)
	}

	rpcEndpoint := os.Args[1]

	client, err := ethclient.Dial(rpcEndpoint)
	if err != nil {
		log.Fatalf("Failed to connect to Ethereum client: %v", err)
	}

	fmt.Println("=== 以太坊区块查询工具 ===")
	fmt.Printf("RPC 端点: %s\n", rpcEndpoint)

	// 查询最新区块头
	header, err := client.HeaderByNumber(context.Background(), nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\n最新区块号: %s\n", header.Number.String())
	fmt.Printf("最新区块哈希: %s\n", header.Hash().Hex())
	fmt.Printf("最新区块时间戳: %d\n", header.Time)
	fmt.Printf("最新区块难度: %d\n", header.Difficulty.Uint64())

	// 查询完整区块信息
	block, err := client.BlockByNumber(context.Background(), header.Number)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\n完整区块信息:\n")
	fmt.Printf("区块号: %d\n", block.Number().Uint64())
	fmt.Printf("区块时间戳: %d\n", block.Time())
	fmt.Printf("区块难度: %d\n", block.Difficulty().Uint64())
	fmt.Printf("区块哈希: %s\n", block.Hash().Hex())
	fmt.Printf("交易数量: %d\n", len(block.Transactions()))

	// 使用 TransactionCount 验证交易数量
	count, err := client.TransactionCount(context.Background(), block.Hash())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("交易数量 (TransactionCount): %d\n", count)

	// 查询前一个区块作为示例
	fmt.Printf("\n前一个区块信息:\n")
	prevBlockNumber := new(big.Int).Sub(header.Number, big.NewInt(1))
	if prevBlockNumber.Sign() >= 0 {
		prevBlock, err := client.BlockByNumber(context.Background(), prevBlockNumber)
		if err != nil {
			fmt.Printf("查询前一个区块失败: %v\n", err)
		} else {
			fmt.Printf("区块号: %d\n", prevBlock.Number().Uint64())
			fmt.Printf("区块时间戳: %d\n", prevBlock.Time())
			fmt.Printf("交易数量: %d\n", len(prevBlock.Transactions()))
		}
	}

	fmt.Println("\n=== 查询完成 ===")
}