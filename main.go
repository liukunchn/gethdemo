package main

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/ethclient"
	"io"
	"math/big"
	"strings"
)

// NOTE: do not EVER embed secrets in the source code like this in production code
var (
	key        = "{\"address\":\"dcfa15345ee5b5dede7f099faf5566cb7f6d3961\",\"crypto\":{\"cipher\":\"aes-128-ctr\",\"ciphertext\":\"960460e86ca0f248378550e2163964b5bf1d7856c233bbb3565ea33eedf335f5\",\"cipherparams\":{\"iv\":\"8727d51a4b3717cdee58a919f7c9c97c\"},\"kdf\":\"scrypt\",\"kdfparams\":{\"dklen\":32,\"n\":262144,\"p\":1,\"r\":8,\"salt\":\"30c591d7c00820fee0e33af51afff713158baf051547d5e1b00ee3ceee762393\"},\"mac\":\"781da9ce2bdf4e8df66b3a391d33cb1d2e3276527780cb9a8df6ffc481a705d3\"},\"id\":\"b78b71ab-ed6c-4dca-aafb-530474d00049\",\"version\":3}"
	passphrase = "Creation password"
)

func main() {
	// 一，部署合约
	// 连接到测试网
	eth, err := ethclient.Dial("http://localhost:8545")
	if err != nil {
		panic(fmt.Errorf("Failed to connect to the Ethereum client: %v", err))
	}
	// 获取chainID
	chainID, err := eth.ChainID(context.Background())
	if err != nil {
		panic(fmt.Errorf("Failed to retrieve chain ID: %v", err))
	}

	// 获取私钥
	json, err := io.ReadAll(strings.NewReader(key))
	if err != nil {
		panic(fmt.Errorf("failed to read key: %v", err))
	}
	key, err := keystore.DecryptKey(json, passphrase)
	if err != nil {
		panic(fmt.Errorf("failed to decrypt key: %v", err))
	}

	// 创建TransactOpts
	auth := bind.NewKeyedTransactor(key.PrivateKey, chainID)

	// 设置部署参数
	deployParams := bind.DeploymentParams{
		Contracts: []*bind.MetaData{&StorageMetaData},
	}

	// 设置部署人
	deployer := bind.DefaultDeployer(auth, eth)

	// 部署
	deployRes, err := bind.LinkAndDeploy(&deployParams, deployer)
	if err != nil {
		panic(fmt.Errorf("error submitting contract: %v", err))
	}

	// 获取部署地址和交易哈希
	address, tx := deployRes.Addresses[StorageMetaData.ID], deployRes.Txs[StorageMetaData.ID]
	fmt.Printf("contract pending deploy: 0x%x\n", address)
	fmt.Printf("transaction waiting to be mined: 0x%x\n", tx.Hash())

	// 在等待入块的时候也可以调用函数
	// 创建合约实例
	storageABI, _ := StorageMetaData.ParseABI()
	contract := Storage{*storageABI}
	instance := contract.Instance(eth, address)
	// &bind.CallOpts{Pending: true}表示访问还没有入块的合约
	val, err := bind.Call(instance, &bind.CallOpts{Pending: true}, contract.PackRetrieve(), contract.UnpackRetrieve)
	if err != nil {
		panic(fmt.Errorf("call returned error: %v", err))
	}
	fmt.Printf("call to method retrieve returned result: %d\n", val)
	// 等待合约入块完成
	if _, err := bind.WaitDeployed(context.Background(), eth, tx.Hash()); err != nil {
		panic(fmt.Errorf("failed waiting for contract deployment: %v", err))
	}
	fmt.Println("contract deployed successfully")

	// 调用函数，发送交易
	tx, err2 := bind.Transact(instance, auth, contract.PackStore(big.NewInt(42069)))
	if err2 != nil {
		panic(fmt.Errorf("failed to submit transaction: %v", err))
	}
	if _, err := bind.WaitMined(context.Background(), eth, tx.Hash()); err != nil {
		panic(fmt.Errorf("error waiting for tx inclusion: %v", err))
	}
	fmt.Println("transaction invoking store method was successfully included")
	{
		// &bind.CallOpts{Pending: true}表示访问还没有入块的合约
		val, err := bind.Call(instance, &bind.CallOpts{Pending: true}, contract.PackRetrieve(), contract.UnpackRetrieve)
		if err != nil {
			panic(fmt.Errorf("call returned error: %v", err))
		}
		fmt.Printf("call to method retrieve returned result: %d\n", val)
	}
}
