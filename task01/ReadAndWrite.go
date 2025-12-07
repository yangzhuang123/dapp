package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"golang.org/x/crypto/sha3"
	"log"
	"math/big"
)

/*
*
  - 1. 环境搭建
    1. 安装必要的开发工具，如 Go 语言环境、 go-ethereum 库。
    2. 注册 Infura 账户，获取 Sepolia 测试网络的 API Key。

2. 查询区块
 1. 编写 Go 代码，使用 ethclient 连接到 Sepolia 测试网络。
 2. 实现查询指定区块号的区块信息，包括区块的哈希、时间戳、交易数量等。
 3. 输出查询结果到控制台。

3. 发送交易
 1. 准备一个 Sepolia 测试网络的以太坊账户，并获取其私钥。
 2. 编写 Go 代码，使用 ethclient 连接到 Sepolia 测试网络。
 3. 构造一笔简单的以太币转账交易，指定发送方、接收方和转账金额。
 4. 对交易进行签名，并将签名后的交易发送到网络。输出交易的哈希值。
*/
func read() {
	// 1. 编写 Go 代码，使用 ethclient 连接到 Sepolia 测试网络。
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/df8f20af32044f4ab5a49f289d02d0cf")
	if err != nil {
		log.Fatal(err)
	}

	// 2. 实现查询指定区块号的区块信息，包括区块的哈希、时间戳、交易数量等。
	blockNumber := big.NewInt(9788759)
	header, err := client.HeaderByNumber(context.Background(), blockNumber)
	if err != nil {
		log.Fatal(err)
	}

	// 3. 输出查询结果到控制台。
	fmt.Println(header.Number.Uint64())     // 9788759
	fmt.Println(header.Time)                // 1765111692
	fmt.Println(header.Difficulty.Uint64()) // 0
	fmt.Println(header.Hash().Hex())        // 0xfe00f791edf64037a452bf806912c6d0f5ffb6d70f03d930068c6e2c5b3f63a5

}

func write() {

	// 1. 编写 Go 代码，使用 ethclient 连接到 Sepolia 测试网络。
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/df8f20af32044f4ab5a49f289d02d0cf")
	if err != nil {
		log.Fatal(err)
	}
	// 1. 准备一个 Sepolia 测试网络的以太坊账户，并获取其私钥。
	// 使用 `HexToECDSA` 方法恢复私钥(用于签署交易的私钥，将被视为密码，永远不应该被共享给别人)
	privateKey, err := crypto.HexToECDSA("263954961e670a9c51ccaaa6b0ac5713bb01d5b50f08d10b8ca56ad5d8816275")
	if err != nil {
		log.Fatal(err)
	}
	// 导入 golang `crypto/ecdsa` 包并使用 `FromECDSA` 方法将其转换为字节。
	privateKeyBytes := crypto.FromECDSA(privateKey)

	//  go-ethereum `hexutil` 包将它转换为十六进制字符串，该包提供了一个带有字节切片的 `Encode` 方法。
	fmt.Println(hexutil.Encode(privateKeyBytes)[2:]) // 然后我们在十六进制编码之后删除“0x”

	// 由于公钥是从私钥派生的，因此 go-ethereum 的加密私钥具有一个返回公钥的 `Public` 方法。
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}
	// 将其转换为十六进制的过程与我们使用转化私钥的过程类似
	publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)
	fmt.Println("from pubKey:", hexutil.Encode(publicKeyBytes)[4:]) // 去掉'0x04'

	// 现在我们拥有公钥，就可以轻松生成你经常看到的公共地址
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	fmt.Println(fromAddress.Hex())

	// 公共地址其实就是公钥的 Keccak-256 哈希，然后我们取最后 40 个字符（20 个字节）并用“0x”作为前缀
	hash := sha3.NewLegacyKeccak256()
	hash.Write(publicKeyBytes[1:])
	fmt.Println("full:", hexutil.Encode(hash.Sum(nil)[:]))
	fmt.Println(hexutil.Encode(hash.Sum(nil)[12:])) // 原长32位，截去12位，保留后20位
	// 2. 编写 Go 代码，使用 ethclient 连接到 Sepolia 测试网络。
	// 3. 构造一笔简单的以太币转账交易，指定发送方、接收方和转账金额。
	// 获取账户的交易随机数
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}
	// 交易 0。01
	value := big.NewInt(10000000000000000) // in wei (1 eth)
	// ETH 转账的燃气应设上限为“21000”单位。
	gasLimit := uint64(21000) // in units
	// 燃气价格必须以 wei 为单位设定
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	toAddress := common.HexToAddress("0xA34d519dF6Ff99e95cFfab344b5b45aB49075f80")
	tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, nil)

	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// 4. 对交易进行签名，并将签名后的交易发送到网络。输出交易的哈希值。
	//使用发件人的私钥对事务进行签名
	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		log.Fatal(err)
	}

	// 签名后的交易发送到网络
	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		log.Fatal(err)
	}

	// 输出交易的哈希值
	fmt.Printf("tx sent: %s", signedTx.Hash().Hex()) //0x8d3cdc49b8ed4be390b5152b6a043b4ab32fef0d0fec97306feb61cc4ab534b2

}
