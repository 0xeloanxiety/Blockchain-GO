package blockchain

import (
	"fmt"
	"bytes"
	"encoding/gob"
	"encoding/hex"
	"crypto/sha256"
	"log"
)

const subsidy=100

// In the UTXO format of accounting, we use these floating types to determine the total balance of each account 
type TxOutput struct{
	Value int // the value of this bill (like a cash bill)
	PubKeyHash []byte// the public key hash 
}

type TxInput struct {
	Txid []byte// this is basically a reference to a previous transaction 
	Vout int	// this is the index in the Vout slice of that previous transaction, ex if in the previous tx, ouput was Alice :10, Bob: 5, and if bob is sending this input and Vout will be 1 here (index of that transaction's Vout slice)
	Signature []byte //signature in the real implementation or a script 
	PubKey []byte // the raw public key of the spender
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

	txin:= TxInput{[]byte{},-1,[]byte{},[]byte{}}
	txout:=*NewTXOutput(subsidy,to)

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

func (out *TxOutput) CanBeUnlockedWith(pubKeyHash []byte) bool {
    return out.IsLockedWithKey(pubKeyHash)
}

func (in *TxInput) CanUnlockOutputWith(pubKeyHash []byte) bool {
    return in.UsesKey(pubKeyHash)
}

func (tx Transaction) IsCoinbase() bool {
    return len(tx.Vin) == 1 && len(tx.Vin[0].Txid) == 0 && tx.Vin[0].Vout == -1
}

func NewUTXOTransaction(from, to string, amount int, bc *Blockchain) *Transaction {
    var inputs []TxInput
    var outputs []TxOutput

	wallets,_:=NewWallets()
	walletFrom:= wallets.GetWallet(from)

	pubKeyHash:= HashPublicKey(walletFrom.PublicKey)
	acc, validOutputs := bc.FindSpendableOutputs(pubKeyHash, amount)
    if acc < amount {
        log.Panic("ERROR: Not enough funds")
    }

    for txid, outs := range validOutputs {
        txID, err := hex.DecodeString(txid)
        if err != nil {
            log.Panic(err)
        }
        for _, out := range outs {
            inputs = append(inputs, TxInput{txID, out, []byte{},walletFrom.PublicKey})
        }
    }

    outputs = append(outputs, *NewTXOutput(amount, to))
    if acc > amount {
        outputs = append(outputs, *NewTXOutput(acc - amount, from)) //change to `from`
    }

    tx := Transaction{nil, inputs, outputs}
    tx.SetID()

    return &tx
}

func (out *TxOutput) Lock(address []byte) {
    pubKeyHash := Base58Decode(address)
    pubKeyHash = pubKeyHash[1 : len(pubKeyHash)-addressChecksumLen] // drop version + checksum
    out.PubKeyHash = pubKeyHash
}

func ValidateAddress(address string) bool {
    pubKeyHash := Base58Decode([]byte(address))
    if len(pubKeyHash) != 25 {
        return false
    }
    actualChecksum := pubKeyHash[len(pubKeyHash)-addressChecksumLen:]
    version := pubKeyHash[0]
    targetChecksum := checksum(append([]byte{version}, pubKeyHash[1:len(pubKeyHash)-addressChecksumLen]...))
    return bytes.Equal(actualChecksum, targetChecksum)
}


func (out *TxOutput) IsLockedWithKey(pubKeyHash []byte) bool {
    return bytes.Equal(out.PubKeyHash, pubKeyHash)
}

func NewTXOutput(value int, address string) *TxOutput{	
	validAdd:= ValidateAddress(address)
	if !validAdd{
		log.Panic("Address checksum validation did not passed")
	}
	txo:= &TxOutput{value,nil}
	txo.Lock([]byte(address))
	return txo
}

func (in *TxInput) UsesKey(pubKeyHash []byte) bool{
	hashPubKey:=HashPublicKey(in.PubKey)
	return bytes.Equal(pubKeyHash,hashPubKey)
}