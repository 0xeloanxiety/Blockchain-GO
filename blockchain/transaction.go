package blockchain

import (
	"fmt"
	"bytes"
	"encoding/gob"
	"encoding/hex"
	"crypto/sha256"
	"log"
)

const subsidy=10

// In the UTXO format of accounting, we use these floating types to determine the total balance of each account 
type TxOutput struct{
	Value int // the value of this bill (like a cash bill)
	ScriptPubKey string// the adress of the owner 
}

type TxInput struct {
	Txid []byte// this is basically a reference to a previous transaction 
	Vout int	// this is the index in the Vout slice of that previous transaction, ex if in the previous tx, ouput was Alice :10, Bob: 5, and if bob is sending this input and Vout will be 1 here (index of that transaction's Vout slice)
	ScriptSig string //signature in the real implementation or a script 
}

type Transaction struct{
	ID 	 []byte // this is the hash of the TxInput and TxOutput of this transaction
	Vin  []TxInput
	Vout []TxOutput
}

func NewCoinbaseTX(to, data string) *Transaction{
	if data == ""{
		data =fmt.Sprintf("Reward to '%s'",to)
	}

	txin:= TxInput{[]byte{},-1,data}
	txout:=TxOutput{subsidy,to}

	tx:= Transaction{nil,[]TxInput{txin},[]TxOutput{txout}}
	tx.SetID()

	return &tx
}

func (tx *Transaction) SetID(){
	var buf bytes.Buffer
	enc:= gob.NewEncoder(&buf)

	if err:=enc.Encode(tx.Vin);err !=nil{
		log.Fatal(err);
	}

	if err:= enc.Encode(tx.Vout); err!=nil{
		log.Fatal(err)
	}

	comibedBytes:=buf.Bytes()

	hash:=sha256.Sum256(comibedBytes)
	tx.ID=hash[:]
}

func (out *TxOutput) CanBeUnlockedWith(unlockingData string) bool {
    return out.ScriptPubKey == unlockingData
}

func (in *TxInput) CanUnlockOutputWith(unlockingData string) bool {
    return in.ScriptSig == unlockingData
}

func (tx Transaction) IsCoinbase() bool {
    return len(tx.Vin) == 1 && len(tx.Vin[0].Txid) == 0 && tx.Vin[0].Vout == -1
}

func NewUTXOTransaction(from, to string, amount int, bc *Blockchain) *Transaction {
    var inputs []TxInput
    var outputs []TxOutput

    acc, validOutputs := bc.FindSpendableOutputs(from, amount)
    if acc < amount {
        log.Panic("ERROR: Not enough funds")
    }

    for txid, outs := range validOutputs {
        txID, err := hex.DecodeString(txid)
        if err != nil {
            log.Panic(err)
        }
        for _, out := range outs {
            inputs = append(inputs, TxInput{txID, out, from})
        }
    }

    outputs = append(outputs, TxOutput{amount, to})
    if acc > amount {
        outputs = append(outputs, TxOutput{acc - amount, from}) //change to `from`
    }

    tx := Transaction{nil, inputs, outputs}
    tx.SetID()

    return &tx
}