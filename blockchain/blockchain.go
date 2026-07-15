package blockchain

import (
	"bytes"
	"encoding/hex"
	"errors"
	"crypto/ecdsa"
	"log"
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
	for _,tx := range transactions{
		// tx.Vin[0].Signature[0] ^= 0xFF this confirms that the transaction fails in case of wrong signature
		if !tx.IsCoinbase(){
			bc.VerifyTransaction(tx)
		}
	}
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

func (bc *Blockchain) VerifyTransaction(tx *Transaction){
	prevTXs:= make(map[string]Transaction)
	for _,vin:= range tx.Vin{
		prevTX,err:=bc.FindTransaction(vin.Txid)
		if err!=nil{
			log.Panic(err)
		}
		prevTXs[hex.EncodeToString(prevTX.ID)]=prevTX
	}
	if !tx.Verify(prevTXs){
		log.Panic("ERROR: Invalid transaction, Verification Failed")
	}
		
}