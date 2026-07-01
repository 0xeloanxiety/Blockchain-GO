// Command blockchain-go is the CLI entrypoint for the blockchain built in this project.
package main

import (
	"github.com/0xeloanxiety/blockchain-go/blockchain"
)

func main() {
	genesisBlock := blockchain.NewBlock("Genesis Block", []byte{})
	blockOne := blockchain.NewBlock("BlockOne", genesisBlock.Hash)
	blockTwo := blockchain.NewBlock("BlockTwo", blockOne.Hash)

	genesisBlock.PrintHashAndPrevHash(0)
	blockOne.PrintHashAndPrevHash(1)
	blockTwo.PrintHashAndPrevHash(2)
}
