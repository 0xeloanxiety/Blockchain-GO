package blockchain

import (
	"fmt"
	"bytes"
	"crypto/sha256"
	"time"
)

type Block struct{
	Timestamp int64
	Data []byte
	PrevBlockHash []byte
	Hash []byte
}

func NewBlock(data string, prevBlockHash []byte) *Block {
	block := &Block{time.Now().Unix(), []byte(data), prevBlockHash, []byte{}}
	block.SetHash()
	return block
}

func (block* Block) SetHash(){
	timestamp:=[]byte(fmt.Sprintf("%x",block.Timestamp))
	hashData:= bytes.Join([][]byte{block.PrevBlockHash,block.Data,timestamp}, []byte{})
	hash:= sha256.Sum256(hashData)
	block.Hash=hash[:]
}

func (block Block) PrintHashAndPrevHash(number int64){
	fmt.Printf("Block Number: %d\nHash         : %x\nPrevBlockHash: %x\n",number,block.Hash,block.PrevBlockHash)
}