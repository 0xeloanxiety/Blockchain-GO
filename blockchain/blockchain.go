package blockchain

import (
	"bytes"
)

type Blockchain struct {
	blocks []*Block
}

//NewBlockchain, AddBlock, Blocks(), and IsValid()

func CreateBlockchain(add string) *Blockchain{
	fTrans:=NewCoinbaseTX(add,"")
	genesis:=NewBlock([]*Transaction{fTrans},[]byte{})
	return &Blockchain{[]*Block{genesis}}
}

func (bc *Blockchain) MineBlock(transactions []*Transaction){
	prevBlock:= bc.blocks[len(bc.blocks)-1]
	newBlock:=NewBlock(transactions,prevBlock.Hash)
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