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

// func (block* Block) SetHash(){
// 	timestamp:=[]byte(fmt.Sprintf("%x",block.Timestamp))// this is like abi.encodePacked in solidity and have the risk of hash collision if multiple fields of same type are here, in this case not possible as it's a single entity
// 	hashData:= bytes.Join([][]byte{block.PrevBlockHash,block.Data,timestamp}, []byte{})
// 	hash:= sha256.Sum256(hashData)
// 	block.Hash=hash[:]
// }

func (block Block) PrintHashAndPrevHash(number int64){
	fmt.Printf("Block Number: %d\nHash         : %x\nPrevBlockHash: %x\n",number,block.Hash,block.PrevBlockHash)
}

