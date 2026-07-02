package blockchain

import (
	"bytes"
)

type Blockchain struct {
	blocks []*Block
}

//NewBlockchain, AddBlock, Blocks(), and IsValid()

func NewBlockchain() *Blockchain{
	genesis:=NewBlock("Genesis Block",[]byte{})
	return &Blockchain{[]*Block{genesis}}
}

func (bc *Blockchain) AddBlock(data string){
	prevBlock:= bc.blocks[len(bc.blocks)-1]
	newBlock:=NewBlock(data,prevBlock.Hash)
	bc.blocks=append(bc.blocks,newBlock)
}

func (bc *Blockchain) Blocks() []*Block{
	return bc.blocks
}

func (bc *Blockchain) IsValid() bool{
	blockSlice:= bc.blocks
	chainLen:=len(blockSlice)
	for i:=1;i<chainLen;i++{
		if !bytes.Equal(blockSlice[i].PrevBlockHash,blockSlice[i-1].Hash){
			return false
		} 
		if !NewProofOfWork(blockSlice[i]).Validate(){
			return false 
		}
	}
	return true
}