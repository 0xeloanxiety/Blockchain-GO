package blockchain

import (
	"math/big"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math"
)

const targetBits = 16

type ProofOfWork struct{
	block *Block
	target *big.Int
}

func NewProofOfWork(b *Block) *ProofOfWork{
	target:=big.NewInt(1)
	target.Lsh(target,uint(256-targetBits))// left shifting 1 to 240 places, which makes the target as 2^240
	return &ProofOfWork{b,target}
}

// Prepares data every time, a new `nonce` is considered in the Run() function
func (pow *ProofOfWork)prepareData(nonce int) []byte{
	data:=bytes.Join([][]byte{
		pow.block.PrevBlockHash,
		pow.block.HashTransactions(),
		IntToHex(pow.block.Timestamp),
		IntToHex(int64(targetBits)),
		IntToHex(int64(nonce)),
	},[]byte{})

	return data
}

func (pow *ProofOfWork)Run() (int,[]byte){
	var hashInt big.Int
	var hash [32]byte
	nonce:=0

	// nonce might not even able to find the hashInt lower than 2^240, but that's very very low probablity in this difficulty setting
	for nonce< math.MaxInt64{
		data:=pow.prepareData(nonce)
		hash=sha256.Sum256(data)
		hashInt.SetBytes(hash[:])

		if hashInt.Cmp(pow.target)==-1 {
			break
		}
		nonce++
	}

	return nonce, hash[:]
}

func (pow *ProofOfWork) Validate() bool{
	var hashInt big.Int
	data:= pow.prepareData(pow.block.Nonce)
	hash:= sha256.Sum256(data)
	hashInt.SetBytes(hash[:])

	return hashInt.Cmp(pow.target)==-1
}

// we are doing this implementation to dont have collision risk due to multiple int64 field and concatenation might be bad, so we use this approach to fix the size of each data to avoid the collision risk
func IntToHex(num int64) []byte{
	buf:= new(bytes.Buffer)
	err:=binary.Write(buf,binary.BigEndian,num)// We are explicitly using BigEndian to avoid processor inconsistency
	if err!= nil{
		panic(err)
	}
	return buf.Bytes()
}
