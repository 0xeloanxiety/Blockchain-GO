package blockchain 

import (
	"github.com/btcsuite/btcutil/base58"
)

// Encode function takes a []byte as input and returns the base58 string as output
func Base58Encode(fullPayload []byte)[]byte{
	encodedStr:= base58.Encode(fullPayload)

	return []byte(encodedStr)
}

//Decode function takes a base58 string as input and returns the original []byte as output
func Base58Decode(address []byte)[]byte{
	decodedBytes:= base58.Decode(string(address))
	return decodedBytes
}