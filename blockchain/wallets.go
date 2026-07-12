package blockchain

import (
	"encoding/gob"
	"bytes"
	"log"
	"os"
)

const walletFile="wallet.dat"

type Wallets struct{
	Wallets map[string]*Wallet
}

func NewWallets() (*Wallets,error){
	wallets:=Wallets{}
	wallets.Wallets= make(map[string]*Wallet)

	err:= wallets.LoadFromFile(walletFile)
	return &wallets,err
}

func (ws *Wallets) CreateWallet() string{
	wallet:= NewWallet()
	address:=string(wallet.GetAddress())

	ws.Wallets[address]=wallet
	return address
}

func (ws *Wallets) GetWallet(address string)Wallet{
	return *ws.Wallets[address]
}

func (ws *Wallets) GetAddresses()[]string{
	var addresses []string
	for address:= range ws.Wallets{
		addresses=append(addresses,address)
	}

	return addresses
}

func (ws *Wallets) LoadFromFile(file string)error {
	if _,err:=os.Stat(file);os.IsNotExist(err){
		return err
	}

	fileContent,err:=os.ReadFile(file)
	if err!=nil{
		log.Panic(err)
	}
	var wallets Wallets

	decoder:=gob.NewDecoder(bytes.NewReader(fileContent))
	if err:=decoder.Decode(&wallets);err!=nil{
		log.Panic(err)
	}

	ws.Wallets=wallets.Wallets
	return nil
}

func (ws *Wallets) SaveToFile(file string) {
	var content bytes.Buffer
	enc:=gob.NewEncoder(&content)

	if err:= enc.Encode(ws);err!=nil{
		log.Panic(err)
	}

	if err:= os.WriteFile(file,content.Bytes(),0644);err!=nil{
		log.Panic(err)
	}
}