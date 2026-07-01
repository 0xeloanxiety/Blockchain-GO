// Command blockchain-go is the CLI entrypoint for the blockchain built in this project.
package main

import (
	"github.com/0xeloanxiety/blockchain-go/blockchain"
	"fmt"
)

func main() {
	genesisBlock := blockchain.NewBlock("Genesis Block", []byte{})
	blockOne := blockchain.NewBlock("BlockOne", genesisBlock.Hash)
	blockTwo := blockchain.NewBlock("BlockTwo", blockOne.Hash)

	genesisBlock.PrintHashAndPrevHash(0)
	blockOne.PrintHashAndPrevHash(1)
	blockTwo.PrintHashAndPrevHash(2)

	val0:=blockchain.NewProofOfWork(genesisBlock).Validate()
	val1:=blockchain.NewProofOfWork(blockOne).Validate()
	val2:=blockchain.NewProofOfWork(blockTwo).Validate()

	fmt.Printf("Validation for 0 :%v\nValidation for 1 :%v\nValidation for 2 :%v",val0,val1,val2)
}
