package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"log"
	"math/big"
)

/**
 * # 任务 2：合约代码生成 任务目标
使用 abigen 工具自动生成 Go 绑定代码，用于与 Sepolia 测试网络上的智能合约进行交互。 具体任务
1. 编写智能合约
 1. 使用 Solidity 编写一个简单的智能合约，例如一个计数器合约。
 2. 编译智能合约，生成 ABI 和字节码文件。
	solcjs --bin Store.sol
	solcjs --abi Store.sol
2. 使用 abigen 生成 Go 绑定代码
 1. 安装 abigen 工具。
 2. 使用 abigen 工具根据 ABI 和字节码文件生成 Go 绑定代码。
	go install github.com/ethereum/go-ethereum/cmd/abigen@latest
	abigen --bin=Count_sol_Count.bin --abi=Count_sol_Count.abi --pkg=task01 --out=count.go
3. 使用生成的 Go 绑定代码与合约交互
 1. 编写 Go 代码，使用生成的 Go 绑定代码连接到 Sepolia 测试网络上的智能合约。
 2. 调用合约的方法，例如增加计数器的值。
 3. 输出调用结果。
*/

const (
	contractAddr = "0xe98B07067B47ccF13A5E22F5679eBDdf9070012b"
)

func main() {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/df8f20af32044f4ab5a49f289d02d0cf")
	if err != nil {
		log.Fatal(err)
	}
	countContract, err := NewTask01(common.HexToAddress(contractAddr), client)
	if err != nil {
		log.Fatal(err)
	}

	privateKey, err := crypto.HexToECDSA("263954961e670a9c51ccaaa6b0ac5713bb01d5b50f08d10b8ca56ad5d8816275")
	if err != nil {
		log.Fatal(err)
	}

	// 初始化交易opt实例
	opt, err := bind.NewKeyedTransactorWithChainID(privateKey, big.NewInt(11155111))
	if err != nil {
		log.Fatal(err)
	}
	// 调用合约方法
	tx, err := countContract.Add(opt, 10)
	if err != nil {
		return
	}
	fmt.Println("tx hash:", tx.Hash().Hex()) //0x076c6d86a7d7e7ee7d72be7da2ceda815583157f7e0fa318924443af97f44876

	// 查询合约中的数据并验证：
	callOpt := &bind.CallOpts{Context: context.Background()}
	valueInContract, err := countContract.Count(callOpt)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("is value saving in contract equals to origin value:", valueInContract == 10)
}

func deployContract() {
	// 连接到以太坊网络
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/df8f20af32044f4ab5a49f289d02d0cf")
	if err != nil {
		log.Fatal(err)
	}

	privateKey, err := crypto.HexToECDSA("263954961e670a9c51ccaaa6b0ac5713bb01d5b50f08d10b8ca56ad5d8816275")
	if err != nil {
		log.Fatal(err)
	}

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("error casting public key to ECDSA")
	}

	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)

	// 获取nonce
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	// 获取建议的gas价格
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	chainId, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainId)
	if err != nil {
		log.Fatal(err)
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0)     // in wei
	auth.GasLimit = uint64(300000) // in units
	auth.GasPrice = gasPrice

	address, tx, instance, err := DeployTask01(auth, client)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(address.Hex())   //0xe98B07067B47ccF13A5E22F5679eBDdf9070012b
	fmt.Println(tx.Hash().Hex()) //0x9dcd23f97dfdb003966c7aee84fdf3f3b7fc3e872a6e6e7e80c40db9bb76a4ee

	_ = instance

}
