// Command blockchain-go is the CLI entrypoint for the blockchain built in this project.
package main

import (
	"log"
	"fmt"

	"github.com/0xeloanxiety/blockchain-go/blockchain"
	bolt "go.etcd.io/bbolt"
)

func main() {

	db, err := bolt.Open("blockchain.db", 0600, nil)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	
	bc, err := blockchain.LoadFromDB(db)
	if err != nil {
		wallets, werr := blockchain.NewWallets()
		if werr!=nil{
			log.Fatal(werr)
		}
		address := wallets.CreateWallet()
		wallets.SaveToFile("wallet.dat")
		fmt.Printf("Genesis address: %s\n", address)
		
		bc = blockchain.CreateBlockchain(address)
		if err:=bc.SaveToDB(db);err!=nil{
			log.Fatal(err)
		}
	} 
	cli:= CLI{bc,db}
	cli.Run()
}
