package blockchain

import (
	"bytes"
	"encoding/gob"
	"fmt"

	bolt "go.etcd.io/bbolt"
)

const blocksBucket = "blocks"
const tipKey = "l"

func encodeBlock(b *Block) ([]byte,error){
	var buf bytes.Buffer
	enc:=gob.NewEncoder(&buf)
	if err:= enc.Encode(b);err!=nil{
		return nil,err
	}
	return buf.Bytes(),nil
}

func decodeBlock(data []byte) (*Block, error){
	var b Block
	dec:=gob.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&b); err!=nil{
		return nil,err
	}
	return &b,nil
}

func (bc *Blockchain) SaveToDB(db *bolt.DB) error{
	return db.Update(func(tx *bolt.Tx) error {
		b,err:=tx.CreateBucketIfNotExists([]byte(blocksBucket))
		if err!=nil{
			return err
		}
		for _,block:= range bc.blocks{
			encoded,err:= encodeBlock(block)
			if err!=nil{
				return err
			}

			if err:=b.Put(block.Hash,encoded); err!=nil{
				return err
			}
		}
		tip:= bc.blocks[len(bc.blocks)-1].Hash
		return b.Put([]byte(tipKey),tip)
	})
}

func LoadFromDB(db *bolt.DB)(*Blockchain,error){
	var blocks []*Block
	err:=db.View(func (tx *bolt.Tx)error{
		b:=tx.Bucket([]byte(blocksBucket))
		if b ==nil {
			return fmt.Errorf("no chain in DB")
		}

		currentBlockHash:=b.Get([]byte(tipKey))// this will return the last block encoded value which is saved 
		for len(currentBlockHash) >0 {// is this loop correctly getting the genesis block ?
			encoded:=b.Get(currentBlockHash)// this will again return the block encoded value but this will def revert for the first time if i am not mistaken as this is trying to get value for an already value and not key 

			block,err:= decodeBlock(encoded)
			if err!=nil {
				return err
			}

			blocks=append(blocks,block)
			currentBlockHash= block.PrevBlockHash
		} 
		return nil 
	})

	if err !=nil{
		return nil,err
	}

	for i,j:=0,len(blocks)-1;i<j;i,j=i+1,j-1{
		blocks[i],blocks[j]=blocks[j],blocks[i]
	}

	return &Blockchain{blocks},nil
}