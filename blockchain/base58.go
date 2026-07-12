package blockchain 

import (
	"github.com/btcsuite/btcutil/base58"
)

func Base58Encode(fullPayload []byte)[]byte{
	encodedStr:= base58.Encode(fullPayload)

	return []byte(encodedStr)
}

func Base58Decode(address []byte)[]byte{
	decodedBytes:= base58.Decode(string(address))
	return decodedBytes
}