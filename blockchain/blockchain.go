package blockchain

import (
	"bytes"
	"encoding/hex"
	"errors"
	"crypto/ecdsa"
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

type UTXO struct {
	TxID  []byte
	Index int
	Out   TxOutput
}

// This function first gets all the spent Outpoints and then check if the output belong to the user with `pubKeyHash` and then if that outpoint is already spent or not.
func (bc *Blockchain) FindUTXOs(pubKeyHash []byte) []UTXO {
	spent := bc.spentOutpoints()

	var utxos []UTXO
	for _, block := range bc.Blocks() {
		for _, tx := range block.Transactions {
			for outIdx, out := range tx.Vout {
				if !out.IsLockedWithKey(pubKeyHash) {
					continue
				}
				if spent[outpointKey(tx.ID, outIdx)] {
					continue
				}
				utxos = append(utxos, UTXO{TxID: tx.ID, Index: outIdx, Out: out})
			}
		}
	}
	return utxos
}

// Balance sums the outputs spendable by pubKeyHash.
func (bc *Blockchain) Balance(pubKeyHash []byte) int {
	balance := 0
	for _, utxo := range bc.FindUTXOs(pubKeyHash) {
		balance += utxo.Out.Value
	}
	return balance
}

func (bc *Blockchain) FindUTXO(pubKeyHash []byte) []TxOutput {
	utxos := bc.FindUTXOs(pubKeyHash)

	outputs := make([]TxOutput, 0, len(utxos))
	for _, utxo := range utxos {
		outputs = append(outputs, utxo.Out)
	}
	return outputs
}

// FindSpendableOutputs picks outputs to cover amount, returning how much it managed to gather and the outpoints it chose, grouped by transaction ID.
func (bc *Blockchain) FindSpendableOutputs(pubKeyHash []byte, amount int) (int, map[string][]int) {
	unspentOutputs := make(map[string][]int)
	accumulated := 0

	for _, utxo := range bc.FindUTXOs(pubKeyHash) {
		if accumulated >= amount {
			break
		}
		txID := hex.EncodeToString(utxo.TxID)
		accumulated += utxo.Out.Value
		unspentOutputs[txID] = append(unspentOutputs[txID], utxo.Index)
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


func (bc *Blockchain) SignTransaction(tx *Transaction, privKey ecdsa.PrivateKey) error{
	prevTXs:= make(map[string]Transaction)
	for _,vin:= range tx.Vin{
		prevTx,err:= bc.FindTransaction(vin.Txid)
		if err!=nil{
			return fmt.Errorf("signing input %x: %w", vin.Txid, err)
		}
		prevTXs[hex.EncodeToString(prevTx.ID)]=prevTx
	}
	tx.Sign(privKey,prevTXs)
	return nil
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

// This function returns hash of 10 most recent blocks to another peer Node so that they can Identify how behind they are from this sending node, and then doubles the gap after 10 last blocks are included on every step untill genesis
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