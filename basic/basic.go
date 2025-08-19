package basic

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"io/ioutil"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"time"
)

func main() {
	// 实例化客户端
	//eth, err := ethclient.Dial("/Users/aaa/chain-data/geth.ipc")
	eth, err := ethclient.Dial("http://localhost:8545")
	if err != nil {
		panic(err)
	}
	defer eth.Close()
	// 查询链id
	{
		chainID, err := eth.ChainID(context.Background())
		if err != nil {
			panic(err)
		}
		fmt.Printf("chain ID: %d\n", chainID)
	}
	// 查询最新区块
	{
		blocks, err := eth.BlockNumber(context.Background())
		if err != nil {
			panic(err)
		}
		fmt.Printf("block number: %d\n", blocks)
	}
	// 本地账户管理
	{
		homeDir, e := os.UserHomeDir()
		if e != nil {
			log.Fatal("Failed to get home directory:", err)
		}
		keystoreDir := filepath.Join(homeDir, "chain-data", "keystore") // Linux/macOS
		ks := keystore.NewKeyStore(keystoreDir, keystore.StandardScryptN, keystore.StandardScryptP)
		accounts := ks.Accounts()
		// 查询账户
		for i, account := range accounts {
			fmt.Printf("Account #%d: %s\n", i+1, account.Address.Hex())
			if i == 2 {
				break
			}
		}
		//// 创建账户
		//newAcc, _ := ks.NewAccount("Creation password")
		//fmt.Println(newAcc)
		//// 查询账户
		//accounts = ks.Accounts()
		//for i, account := range accounts {
		//	fmt.Printf("Account #%d: %s\n", i+1, account.Address.Hex())
		//}
	}
	// 查询账户余额
	{
		address := common.HexToAddress("0x71562b71999873DB5b286dF957af199Ec94617F7")
		balance, err := eth.BalanceAt(context.Background(), address, nil)
		if err != nil {
			panic(err)
		}
		fmt.Printf("Wei of Account %s: %v\n", address.Hex(), balance)
		balanceETH := new(big.Float).Quo(
			new(big.Float).SetInt(balance),
			new(big.Float).SetInt(big.NewInt(1e18)),
		)
		fmt.Printf("Eth of Account %s: %v\n", address.Hex(), balanceETH)
	}
	// eth转账
	var txHash common.Hash
	{
		// 1. 连接以太坊节点
		// 2. 加载发送方私钥
		privateKeyHex := getPrivateKeyHex() // 替换为你的私钥（Hex 格式，不带 0x）
		privateKey, err := crypto.HexToECDSA(privateKeyHex)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("From Private Key:", privateKeyHex)

		// 3. 获取发送方公钥和地址
		publicKey := privateKey.Public()
		publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
		if !ok {
			log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
		}
		fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
		fmt.Println("From Public Key:", publicKey)
		fmt.Println("From Address:", fromAddress)

		// 4. 设置接收方地址
		toAddress := common.HexToAddress("0xDcfa15345eE5b5DEDE7F099fAF5566cB7f6D3961") // 替换为目标地址

		// 5. 获取 Nonce（交易计数器）
		nonce, err := eth.PendingNonceAt(context.Background(), fromAddress)
		if err != nil {
			log.Fatal(err)
		}

		// 6. 设置转账金额（ETH → Wei）
		amount := big.NewInt(1000000000000000000) // 1 ETH = 10^18 Wei
		gasLimit := uint64(21000)                 // 标准转账的 Gas 限制

		// 9. 获取链 ID（用于签名）
		chainID, err := eth.NetworkID(context.Background())
		if err != nil {
			log.Fatal(err)
		}

		// 8. 构造交易
		tipCap, _ := eth.SuggestGasTipCap(context.Background())
		feeCap, _ := eth.SuggestGasPrice(context.Background())
		tx := types.NewTx(
			&types.DynamicFeeTx{
				ChainID:   chainID,
				Nonce:     nonce,
				GasTipCap: tipCap,
				GasFeeCap: feeCap,
				Gas:       gasLimit,
				To:        &toAddress,
				Value:     amount,
				Data:      nil,
			})

		// 10. 签名交易
		signedTx, err := types.SignTx(tx, types.NewLondonSigner(chainID), privateKey)
		if err != nil {
			log.Fatal(err)
		}

		// 11. 发送交易
		err = eth.SendTransaction(context.Background(), signedTx)
		if err != nil {
			log.Fatal(err)
		}

		// 等待6个区块确认
		time.Sleep(6 * time.Second)

		// 12. 输出交易哈希
		fmt.Printf("ETH 转账已发送！\n交易哈希: %s\n", signedTx.Hash().Hex())
		txHash = signedTx.Hash()

	}

	// 查询账户余额
	{
		address := common.HexToAddress("0xDcfa15345eE5b5DEDE7F099fAF5566cB7f6D3961")
		balance, err := eth.BalanceAt(context.Background(), address, nil)
		if err != nil {
			panic(err)
		}
		fmt.Printf("Wei of Account %s: %v\n", address.Hex(), balance)
		balanceETH := new(big.Float).Quo(
			new(big.Float).SetInt(balance),
			new(big.Float).SetInt(big.NewInt(1e18)),
		)
		fmt.Printf("Eth of Account %s: %v\n", address.Hex(), balanceETH)
	}

	// 查询交易
	{
		// 要查询的交易哈希
		// 1. 获取交易详情
		tx, isPending, err := eth.TransactionByHash(context.Background(), txHash)
		if err != nil {
			log.Fatal(err)
		}
		if isPending {
			fmt.Println("交易尚未打包！")
			return
		}

		// 2. 获取交易收据（包含状态、Gas 使用量等）
		receipt, err := eth.TransactionReceipt(context.Background(), txHash)
		if err != nil {
			log.Fatal(err)
		}

		// 3. 解析交易信息
		fmt.Println("=== 交易详情 ===")
		fmt.Printf("哈希: %s\n", tx.Hash().Hex())
		fmt.Printf("区块号: %d\n", receipt.BlockNumber.Uint64())
		fmt.Printf("发送方: %s\n", getSender(eth, tx)) // 需要额外函数解析发送方
		fmt.Printf("接收方: %s\n", tx.To().Hex())
		fmt.Printf("金额: %s ETH\n", weiToEth(tx.Value()))
		fmt.Printf("Gas 价格: %s Gwei\n", weiToGwei(tx.GasPrice()))
		fmt.Printf("Gas 消耗量: %d\n", receipt.GasUsed)
		fmt.Printf("状态: %s\n", getStatus(receipt.Status))
	}

	// 部署合约

	// 加载合约

	// 执行合约函数

	// 监听合约事件

	// 查询代币余额

	// 代币转账

}

/*
*
也可以通过控制台获取

	# 1. 进入 Geth 控制台
	geth attach

	# 2. 列出所有账户
	> eth.accounts
	["0x123...", "0x456..."]

	# 3. 尝试导出私钥（需要密码，但可能失败）
	> personal.exportRawKey(eth.accounts[0], "your_password")
	"私钥（Hex 格式）"
*/
func getPrivateKeyHex() string {
	// 1. 设置 keystore 目录
	homeDir, e := os.UserHomeDir()
	if e != nil {
		log.Fatal("Failed to get home directory:", e)
	}
	keystoreDir := filepath.Join(homeDir, "chain-data", "keystore") // Linux/macOS

	// 2. 读取 keystore 文件（假设只有一个账户）
	files, err := ioutil.ReadDir(keystoreDir)
	if err != nil {
		log.Fatal("Failed to read keystore dir:", err)
	}
	if len(files) == 0 {
		log.Fatal("No accounts found in keystore")
	}

	// 3. 加载第一个账户的 keystore 文件
	keystoreFile := filepath.Join(keystoreDir, files[0].Name())
	keyJSON, err := ioutil.ReadFile(keystoreFile)
	if err != nil {
		log.Fatal("Failed to read keystore file:", err)
	}

	// 4. 输入密码解密私钥
	password := "" // 替换为你的 keystore 密码
	key, err := keystore.DecryptKey(keyJSON, password)
	if err != nil {
		log.Fatal("Failed to decrypt key:", err)
	}

	// 5. 获取私钥（Hex 格式）
	privateKeyHex := fmt.Sprintf("%x", key.PrivateKey.D.Bytes())

	return privateKeyHex
}

func waitFor6Blocks(client *ethclient.Client, txHash common.Hash) error {
	ctx := context.Background()
	maxRetries := 12 // 最长等待1分钟（5秒*12次）

	// 1. 等待交易首次出现
	var receipt *types.Receipt
	var err error
	for i := 0; i < maxRetries; i++ {
		receipt, err = client.TransactionReceipt(ctx, txHash)
		if err == nil {
			break
		}
		if i == maxRetries-1 {
			return fmt.Errorf("transaction not found after %d retries", maxRetries)
		}
		time.Sleep(5 * time.Second)
	}

	// 2. 等待6个区块确认
	initialBlock := receipt.BlockNumber.Uint64()
	for {
		currentBlock, err := client.BlockNumber(ctx)
		if err != nil {
			return fmt.Errorf("failed to get block number: %v", err)
		}

		if currentBlock >= initialBlock+6 {
			fmt.Printf("✅ 交易 %s 已确认 (%d/6)\n", txHash.Hex(), currentBlock-initialBlock)
			return nil
		}

		time.Sleep(10 * time.Second)
		fmt.Printf("等待确认... (%d/6)\n", currentBlock-initialBlock)
	}
}

// 辅助函数：从交易中解析发送方地址
func getSender(client *ethclient.Client, tx *types.Transaction) string {
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		return "未知"
	}
	sender, err := types.Sender(types.NewEIP155Signer(chainID), tx)
	if err != nil {
		return "解析失败"
	}
	return sender.Hex()
}

// 辅助函数：将 wei 转换为 ETH
func weiToEth(wei *big.Int) string {
	eth := new(big.Float).Quo(
		new(big.Float).SetInt(wei),
		new(big.Float).SetInt(big.NewInt(1e18)),
	)
	return eth.String()
}

// 辅助函数：将 wei 转换为 Gwei
func weiToGwei(wei *big.Int) string {
	gwei := new(big.Float).Quo(
		new(big.Float).SetInt(wei),
		new(big.Float).SetInt(big.NewInt(1e9)),
	)
	return gwei.String()
}

// 辅助函数：转换交易状态
func getStatus(status uint64) string {
	if status == 1 {
		return "成功"
	}
	return "失败"
}
