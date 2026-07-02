// Command blockchain-go is the CLI entrypoint for the blockchain built in this project.
package main

import (
	"github.com/0xeloanxiety/blockchain-go/blockchain"
	"fmt"
	// "crypto/sha256"
)

func main() {
	// genesisBlock := blockchain.NewBlock("Genesis Block", []byte{})
	// blockOne := blockchain.NewBlock("BlockOne", genesisBlock.Hash)
	// blockTwo := blockchain.NewBlock("BlockTwo", blockOne.Hash)

	// genesisBlock.PrintHashAndPrevHash(0)
	// blockOne.PrintHashAndPrevHash(1)
	// blockTwo.PrintHashAndPrevHash(2)

	// val0:=blockchain.NewProofOfWork(genesisBlock).Validate()
	// val1:=blockchain.NewProofOfWork(blockOne).Validate()
	// val2:=blockchain.NewProofOfWork(blockTwo).Validate()

	// fmt.Printf("Validation for 0 :%v\nValidation for 1 :%v\nValidation for 2 :%v",val0,val1,val2)

	bc:=blockchain.NewBlockchain()
	bc.AddBlock("First Block")
	bc.AddBlock("Second Block")

	for i, block := range bc.Blocks(){
		block.PrintHashAndPrevHash(int64(i))
		// if i==1{// when altered
		// 	newHashData:= block.Hash[1:]
		// 	newHash:=sha256.Sum256(newHashData)
		// 	block.Hash=newHash[:]
		// 	block.PrintHashAndPrevHash(int64(1))
		// }
	}

	validBlockchain:= bc.IsValid()
	fmt.Printf(" Validity of Blockchain: %v", validBlockchain)
}
