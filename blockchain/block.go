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
	Nonce int
}

func NewBlock(data string, prevBlockHash []byte) *Block {
	block := &Block{time.Now().Unix(), []byte(data), prevBlockHash, []byte{},0}
	non,hash:=NewProofOfWork(block).Run()
	block.Nonce=non
	block.Hash=hash
	return block
}

func (block* Block) SetHash(){
	timestamp:=[]byte(fmt.Sprintf("%x",block.Timestamp))// this is like abi.encodePacked in solidity and have the risk of hash collision if multiple fields of same type are here, in this case not possible as it's a single entity
	hashData:= bytes.Join([][]byte{block.PrevBlockHash,block.Data,timestamp}, []byte{})
	hash:= sha256.Sum256(hashData)
	block.Hash=hash[:]
}

func (block Block) PrintHashAndPrevHash(number int64){
	fmt.Printf("Block Number: %d\nHash         : %x\nPrevBlockHash: %x\n",number,block.Hash,block.PrevBlockHash)
}

