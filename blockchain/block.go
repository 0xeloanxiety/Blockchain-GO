package blockchain

import (
	"fmt"
	"bytes"
	"crypto/sha256"
	"time"
)

type Block struct{
	Timestamp int64
	Transactions []*Transaction
	PrevBlockHash []byte
	Hash []byte
	Nonce int
}

func NewBlock(transactions []*Transaction, prevBlockHash []byte) *Block {
    return newBlockAt(transactions, prevBlockHash, time.Now().Unix())
}

func newBlockAt(transactions []*Transaction, prevBlockHash []byte, timestamp int64) *Block {
    block := &Block{timestamp, transactions, prevBlockHash, []byte{}, 0}
    non, hash := NewProofOfWork(block).Run()
    block.Nonce = non
    block.Hash = hash
    return block
}

func (block *Block) HashTransactions() []byte{
	var txHashes [][]byte
	for _,tx:=range block.Transactions{
		txHashes=append(txHashes,tx.ID)
	}

	txHash:=sha256.Sum256(bytes.Join(txHashes,[]byte{}))
	return txHash[:]
}

func (block Block) PrintHashAndPrevHash(number int64){
	fmt.Printf("Block Number: %d\nHash         : %x\nPrevBlockHash: %x\n",number,block.Hash,block.PrevBlockHash)
}

