package blockchain

import (
	"bytes"
	"encoding/hex"
	"errors"
	"crypto/ecdsa"
	"log"
	"fmt"
)

var (
    ErrOrphan       = errors.New("orphan: parent not found")
    ErrInvalidBlock = errors.New("invalid block")
	ErrNotLonger    = errors.New("incoming chain is not longer; keeping ours")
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

func (bc *Blockchain) MineBlock(transactions []*Transaction)error{
	spent:=bc.spentOutpoints()

	for _,tx := range transactions{
		if tx.IsCoinbase(){
			continue
		}
		
		if err:=bc.VerifyTransaction(tx);err!=nil{
			return err
		}

		for _,vin := range tx.Vin{
			key:= outpointKey(vin.Txid,vin.Vout)
			if spent[key]{// checking if the same output is used again or not in the input to avoid double- spend
				return fmt.Errorf("double-spend: output %s already spent,",key)
			}
			spent[key]=true
		}
	}
	prevBlock:= bc.blocks[len(bc.blocks)-1]
	newBlock:=NewBlock(transactions,prevBlock.Hash)
	bc.blocks=append(bc.blocks,newBlock)
	return nil
}

func (bc *Blockchain) Blocks() []*Block{
	return bc.blocks
}

func (bc *Blockchain) IsValid() bool{
	return validateChain(bc.blocks)==nil
}

func (bc *Blockchain) AddBlock(b *Block)error{
	data,err:= encodeBlock(b)
	if err!=nil{
		return err
	}

	block,err:= decodeBlock(data)
	if err!=nil{
		return err
	}

	succ:=NewProofOfWork(block).Validate()
	if !succ{
		return ErrInvalidBlock
	}

	currentTipHash:=bc.Blocks()[len(bc.Blocks())-1].Hash
	if !bytes.Equal(currentTipHash,block.PrevBlockHash){
		return ErrOrphan
	}

	bc.blocks=append(bc.blocks,block)
	return nil
}


func validateChain(blocks []*Block) error{
	chainLen:=len(blocks)
	for i:=1;i<chainLen;i++{
		if !bytes.Equal(blocks[i].PrevBlockHash,blocks[i-1].Hash){
			return fmt.Errorf("bad link at height %d", i)
		} 
		if !NewProofOfWork(blocks[i]).Validate(){
			return fmt.Errorf("bad proof-of-work at height %d", i)
		}
	}
	return nil
}

func (bc *Blockchain) FindUnspentTransactions(pubKeyHash []byte) []Transaction{
	var unspentTXs []Transaction
	spentTXOs:= make(map[string][]int)

	blocks:=bc.Blocks()
	for i:=len(blocks)-1;i>=0;i--{//backward traversal to avoid over-count
		block:= blocks[i]
		
		for j:= len(block.Transactions)-1;j>=0;j--{// to avoid over-count inside the block
			tx:=block.Transactions[j]
			txID:=hex.EncodeToString(tx.ID)

			OuterLoop:
				for outId, out:= range tx.Vout{
					if spentTXOs[txID]!=nil {
						for _,spentOut:=range spentTXOs[txID]{
							if spentOut==outId{
								continue OuterLoop
							}
						}
					}

					if out.IsLockedWithKey(pubKeyHash){
						unspentTXs=append(unspentTXs,*tx)
					}
				}
				if !tx.IsCoinbase(){
					for _,in := range tx.Vin{
						if in.UsesKey(pubKeyHash){
							inTxID:=hex.EncodeToString(in.Txid)
							spentTXOs[inTxID]=append(spentTXOs[inTxID],in.Vout)
						}
					}
				}
		}
	}
	return unspentTXs
} 

func (bc *Blockchain) FindUTXO(pubKeyHash []byte) []TxOutput {
    var UTXOs []TxOutput
    unspentTransactions := bc.FindUnspentTransactions(pubKeyHash)

    for _, tx := range unspentTransactions {
        for _, out := range tx.Vout {
            if out.IsLockedWithKey(pubKeyHash) {
                UTXOs = append(UTXOs, out)
            }
        }
    }

    return UTXOs
}

func (bc *Blockchain) FindSpendableOutputs(pubKeyHash []byte, amount int) (int, map[string][]int) {
    unspentOutputs := make(map[string][]int)
    unspentTXs := bc.FindUnspentTransactions(pubKeyHash)
    accumulated := 0

	Work:
		for _, tx := range unspentTXs {
			txID := hex.EncodeToString(tx.ID)

			for outIdx, out := range tx.Vout {
				if out.IsLockedWithKey(pubKeyHash) && accumulated < amount {
					accumulated += out.Value
					unspentOutputs[txID] = append(unspentOutputs[txID], outIdx)

					if accumulated >= amount {
						break Work
					}
				}
			}
		}

    return accumulated, unspentOutputs
}


func (bc *Blockchain) FindTransaction(ID []byte)(Transaction,error){
	for _,block := range bc.Blocks(){
		for _,tx:= range block.Transactions{
			if bytes.Equal(tx.ID,ID){
				return *tx,nil
			}
		}
	}
	return Transaction{},errors.New("Transaction is not found")
}


func (bc *Blockchain) SignTransaction(tx *Transaction, privKey ecdsa.PrivateKey){
	prevTXs:= make(map[string]Transaction)
	for _,vin:= range tx.Vin{
		prevTx,err:= bc.FindTransaction(vin.Txid)
		if err!=nil{
			log.Panic(err)
		}
		prevTXs[hex.EncodeToString(prevTx.ID)]=prevTx
	}
	tx.Sign(privKey,prevTXs)
}

func (bc *Blockchain) VerifyTransaction(tx *Transaction)error{
	prevTXs:= make(map[string]Transaction)
	for _,vin:= range tx.Vin{
		prevTX,err:=bc.FindTransaction(vin.Txid)
		if err!=nil{
			return err
		}
		prevTXs[hex.EncodeToString(prevTX.ID)]=prevTX
	}
	if !tx.Verify(prevTXs){// this part is used to verify the signature of the transaction
		return errors.New("ERROR: Invalid transaction, Verification Failed")
	}
	return nil
}

func outpointKey(txid []byte, vout int) string {
    return fmt.Sprintf("%x:%d", txid, vout)
}

// This function scans the whole blockchain and in that each block and each transaction in that block and for every non Coinbase Transaction, it flags the input(cash note) to be used and marks it as true
func (bc *Blockchain) spentOutpoints() map[string]bool {
    spent := make(map[string]bool)
    for _, block := range bc.Blocks() {
        for _, tx := range block.Transactions {
            if tx.IsCoinbase() {
                continue 
            }
            for _, vin := range tx.Vin {
                spent[outpointKey(vin.Txid, vin.Vout)] = true
            }
        }
    }
    return spent
}

func (bc *Blockchain) ReplaceChain(newBlocks []*Block) error{
	if len(newBlocks)<=len(bc.blocks){
		return ErrNotLonger
	}

	cloned,err := CopyBlocks(newBlocks);
	if err!=nil{
		return fmt.Errorf("chain copy is unsuccessful %w", err)
	}

    if err := validateChain(cloned); err != nil {
        return fmt.Errorf("incoming chain is invalid: %w", err)
    }
	
	bc.blocks=cloned
	return nil
}

func CopyBlocks(blocks []*Block) ([]*Block, error) {
	cloneChain:=make([]*Block,len(blocks));
	for i, b := range blocks {
    	data, err := encodeBlock(b)
    	if err != nil {
			return nil,err
		}
    	cloneChain[i], err = decodeBlock(data)   // fresh memory, no shared pointer
    	if err != nil {
			return nil,err 
		}
	}
	return cloneChain,nil;
}

func (bc *Blockchain) FindBlock(hash []byte)int{
	for i,b:= range bc.blocks{
		if bytes.Equal(b.Hash,hash){
			return i
		}
	}
	return -1
}

func (bc *Blockchain) Locator() [][]byte {
	var locator [][]byte
	blocks:=bc.Blocks()
	index:=len(blocks)-1
	step:=1

	for index>0{
		locator=append(locator,blocks[index].Hash)
		index-=step
		if index < 0 {
	        index = 0
        }
		if len(locator)>10{
			step*=2
		}

	}

	locator=append(locator,blocks[index].Hash)
	return locator
}

func (bc *Blockchain) AdoptBranch(delta []*Block) error {// delta are the blocks sent from the other node when asked for "getblocks"
    if len(delta) == 0 {
        return nil
    }

    fork := bc.FindBlock(delta[0].PrevBlockHash)
    if fork < 0 {
        return ErrOrphan
    }

	candidate:=make([]*Block,0,fork+1+len(delta))

	candidate=append(candidate,bc.Blocks()[:fork+1]...)
	candidate=append(candidate,delta...)

    return bc.ReplaceChain(candidate)   
}