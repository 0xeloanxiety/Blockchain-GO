package blockchain

import (
	"fmt"
	"log"
	"bytes"
	"math/big"
	"encoding/gob"
	"crypto/sha256"
    "crypto/ecdsa"
    "crypto/elliptic"
    "crypto/rand"
	"golang.org/x/crypto/ripemd160"
)

const version =byte(0x00)
const addressChecksumLen=4

type Wallet struct{
	PrivateKey ecdsa.PrivateKey
	PublicKey []byte
}

// 256-bit long private key is generated
// ecdsa.Private key consists of two fields -> D *big.Int & PublicKey(this consists of Curve, X&Y)
func newKeyPair() (ecdsa.PrivateKey, []byte){
	curve:=elliptic.P256()
	privateKeyPtr,err:= ecdsa.GenerateKey(curve,rand.Reader)
	if err!=nil{
		log.Panic(err)
	}
	
	x:= privateKeyPtr.PublicKey.X
	y:=privateKeyPtr.PublicKey.Y
	bufx:= make([]byte,32)
	bufy:=make([]byte,32)
	x.FillBytes(bufx)
	y.FillBytes(bufy)

	pubKey:= append(bufx,bufy...)
	return *privateKeyPtr,pubKey
}

func NewWallet() *Wallet{
	privKey,pubKey:=newKeyPair()
	return &Wallet{privKey,pubKey}
}

/** 
* gobWallet is the serializable form of a Wallet. We only store the private
* key scalar D (plus the public key bytes); the curve is always P256 and is
* rebuilt on decode, avoiding gob's inability to encode elliptic.Curve.
*/
type gobWallet struct{
	D []byte
	PublicKey []byte
}

/**
* This function will be used internally when encoding, Saving the Wallets into file,this method
* overrides the default way of encoding Wallet (which was not possible due to gob's inability to encode)
* For more detail, head over to README.
*/
func (w Wallet) GobEncode() ([]byte,error){
	var buf bytes.Buffer
	enc:= gob.NewEncoder(&buf)
	err:= enc.Encode(gobWallet{
		D: w.PrivateKey.D.Bytes(),
		PublicKey: w.PublicKey,
	})
	return buf.Bytes(),err
}

/**
* This function will be used internally when decoding,loading the Wallets from the file,this method
* overrides the default way of decoding Wallet (which was not possible due to gob's inability to decode)
* For more detail, head over to README.
*/
func (w *Wallet) GobDecode(data []byte) error{
	var gw gobWallet
	dec:= gob.NewDecoder(bytes.NewReader(data))
	if err:= dec.Decode(&gw);err!=nil{
		return err
	}

	curve:= elliptic.P256()
	d:= new(big.Int).SetBytes(gw.D)
	x,y:= curve.ScalarBaseMult(gw.D)

	w.PrivateKey= ecdsa.PrivateKey{
		PublicKey: ecdsa.PublicKey{Curve: curve, X: x, Y: y},
		D: d,
	}
	w.PublicKey= gw.PublicKey
	return nil
}

// Returns the Address by hashing the PublicKey and returns the 20 bytes
func HashPublicKey(pubKey []byte) []byte{
	hashedKey:= sha256.Sum256(pubKey)

	ripemd160Hasher:=ripemd160.New()
	_,err := ripemd160Hasher.Write(hashedKey[:])
	if err!=nil{
		log.Panic(err)
	}
	return ripemd160Hasher.Sum(nil)
}

func checksum(payload []byte)[]byte{
	firstHash:= sha256.Sum256(payload)
	secondHash:= sha256.Sum256(firstHash[:])
	return secondHash[:addressChecksumLen]
} 

func (w Wallet) GetAddress() []byte{
	pubKeyHash:=HashPublicKey(w.PublicKey)

	payloadWithVersion:= append([]byte{version},pubKeyHash...)
	checksum:= checksum(payloadWithVersion)

	fullPayload:= append(payloadWithVersion,checksum...)
	address := Base58Encode(fullPayload)

	return address
}

// Checks if the address is correct and returns the PublicKeyHash by removing the version and checksum from the address
func AddressToPubKeyHash(address string) ([]byte, error) {
	if !ValidateAddress(address) {
		return nil, fmt.Errorf("invalid address %q", address)
	}
	decoded := Base58Decode([]byte(address))
	return decoded[1 : len(decoded)-addressChecksumLen], nil
}

