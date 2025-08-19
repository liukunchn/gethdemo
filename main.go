package main

import "github.com/ethereum/go-ethereum/ethclient"

func main() {
	// 实例化客户端
	//eth, err := ethclient.Dial("/Users/aaa/chain-data/geth.ipc")
	eth, err := ethclient.Dial("http://localhost:8545")
	if err != nil {
		panic(err)
	}
	defer eth.Close()
}
