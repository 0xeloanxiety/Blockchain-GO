package blockchain

import (
	"fmt"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"crypto/sha256"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/elliptic"
	"math/big"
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
	Vout int	// this is the index in the Vout slice of that previous transaction, ex if in the previous tx, ouput was Alice :10, Bob: 5, and if bob is sending this input,then Vout will be 1 here (index of that transaction's Vout slice)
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

	txin:= TxInput{[]byte{},-1,[]byte{},[]byte(data)}// data is added here to ensure that the coinbase txs don't have identical txIds
	txout:=*NewTXOutput(subsidy,to)

	tx:= Transaction{nil,[]TxInput{txin},[]TxOutput{txout}}
	tx.SetID()

	return &tx
}

// Taking `height` and `to` makes the data unique as well as deterministic 
func NewMinerCoinbaseTX(to string, height int) *Transaction {
	return NewCoinbaseTX(to, fmt.Sprintf("Reward to '%s' at height %d", to, height))
}

func writeBytes(buf *bytes.Buffer, b []byte) {
    buf.Write(IntToHex(int64(len(b))))
    buf.Write(b)
}

func (tx *Transaction) Serialize() []byte{
	var buf bytes.Buffer

	binary.Write(&buf,binary.BigEndian,len(tx.Vin))
	for _,vin:= range tx.Vin{
		vout:= IntToHex(int64(vin.Vout))
		writeBytes(&buf,vin.Txid)
		writeBytes(&buf,vout)
		writeBytes(&buf,vin.Signature)
		writeBytes(&buf,vin.PubKey)
	}

	binary.Write(&buf,binary.BigEndian,len(tx.Vout))
	for _,vout:= range tx.Vout{
		value:= IntToHex(int64(vout.Value))
		writeBytes(&buf,value)
		writeBytes(&buf,vout.PubKeyHash)
	}
	return buf.Bytes()
}

func (tx *Transaction) Hash() []byte{
	hash:=sha256.Sum256(tx.Serialize())
	return hash[:]
}

func (tx *Transaction) SetID(){
	tx.ID= tx.Hash()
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

// NewUTXOTransaction builds a signed transaction moving amount from the given
// wallet to the address to, returning any change to the sender.
//
// The wallet is passed in rather than loaded from disk here: which wallet file
// to read is a decision for the caller, not for the transaction layer.
func NewUTXOTransaction(from *Wallet, to string, amount int, bc *Blockchain) (*Transaction, error) {
    var inputs []TxInput
    var outputs []TxOutput

	if amount <= 0 {
		return nil, fmt.Errorf("amount must be positive, got %d", amount)
	}
	if !ValidateAddress(to) {
		return nil, fmt.Errorf("invalid recipient address %q", to)
	}

	fromAddress := string(from.GetAddress())
	pubKeyHash := HashPublicKey(from.PublicKey)

	acc, validOutputs := bc.FindSpendableOutputs(pubKeyHash, amount)
    if acc < amount {
        return nil, fmt.Errorf("not enough funds: %s holds %d, tried to send %d", fromAddress, acc, amount)
    }

    for txid, outs := range validOutputs {
        txID, err := hex.DecodeString(txid)
        if err != nil {
            return nil, err
        }
        for _, out := range outs {
            inputs = append(inputs, TxInput{txID, out, []byte{}, from.PublicKey})
        }
    }

    outputs = append(outputs, *NewTXOutput(amount, to))
    if acc > amount {
        outputs = append(outputs, *NewTXOutput(acc - amount, fromAddress)) //change back to the sender
    }

    tx := Transaction{nil, inputs, outputs}
    tx.SetID()

	if err := bc.SignTransaction(&tx, from.PrivateKey); err != nil {
		return nil, err
	}

    return &tx, nil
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

func (tx *Transaction) TrimmedCopy() Transaction{
	var inputs []TxInput
	var outputs []TxOutput

	for _,vin := range tx.Vin{
		inputs = append(inputs, TxInput{vin.Txid,vin.Vout, nil,nil})
	}

	for _,vout := range tx.Vout{
		outputs = append(outputs, TxOutput{vout.Value,vout.PubKeyHash}) 
	}

	return Transaction{tx.ID, inputs,outputs}
}

// This function is used to Sign a transaction, and it avoids signing the transaction with PublicKey or Signature set to something
func (tx *Transaction) Sign(privKey ecdsa.PrivateKey, prevTXs map[string]Transaction){
	if tx.IsCoinbase(){
		return 
	}

	txCopy:= tx.TrimmedCopy()

	for inputID,vin:= range txCopy.Vin{
		prevTx:= prevTXs[hex.EncodeToString(vin.Txid)]
		txCopy.Vin[inputID].Signature = nil
		txCopy.Vin[inputID].PubKey= prevTx.Vout[vin.Vout].PubKeyHash

		dataToSign := txCopy.Hash()

		r,s,err:= ecdsa.Sign(rand.Reader,&privKey,dataToSign)
		if err!=nil{
			log.Panic(err)
		}
		bufr:= make([]byte,32)
		bufs:= make([]byte,32)
		r.FillBytes(bufr)
		s.FillBytes(bufs)
		signature:= append(bufr,bufs...)

		tx.Vin[inputID].Signature=signature
		txCopy.Vin[inputID].PubKey=nil// it is here so as to ensure that this Public Key is not used for signing the next vin in case of multiple Vin's (this is inside the loop, so if the loop goes next time, the loop will sign txCopy.Hash() which will include this signature)
	}
}

func (tx *Transaction) Verify(prevTXs map[string]Transaction)bool{
	if tx.IsCoinbase() {
		return true
	}

	txCopy:= tx.TrimmedCopy()
	curve:= elliptic.P256()

	for inputId,vin:= range tx.Vin{
		prevTx := prevTXs[hex.EncodeToString(vin.Txid)]
        txCopy.Vin[inputId].Signature = nil// isn't this thing already nil?
        txCopy.Vin[inputId].PubKey = prevTx.Vout[vin.Vout].PubKeyHash

        dataToVerify := txCopy.Hash()

		r := new(big.Int).SetBytes(vin.Signature[:len(vin.Signature)/2])
        s := new(big.Int).SetBytes(vin.Signature[len(vin.Signature)/2:])
        x := new(big.Int).SetBytes(vin.PubKey[:len(vin.PubKey)/2])
        y := new(big.Int).SetBytes(vin.PubKey[len(vin.PubKey)/2:])

		rawPubKey := ecdsa.PublicKey{Curve: curve, X: x, Y: y}
        if !ecdsa.Verify(&rawPubKey, dataToVerify, r, s) {
            return false
        }
        txCopy.Vin[inputId].PubKey = nil
	}

	return true
}