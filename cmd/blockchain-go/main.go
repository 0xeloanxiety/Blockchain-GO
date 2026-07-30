// Command blockchain-go is the CLI entrypoint for the blockchain built in this project.
package main

import (
	"log"
	"fmt"
	"os"

	"github.com/0xeloanxiety/blockchain-go/blockchain"
	bolt "go.etcd.io/bbolt"
)

func main() {
	if len(os.Args) > 1 {
    	switch os.Args[1] {
    	case "listen":
    	    runListen(len(os.Args)>2&& os.Args[2]=="deaf")
    	    return
    	case "dial":
    	    runDial(len(os.Args) > 2 && os.Args[2] == "rogue")
    	    return
    	case "sim":
    	    runSim()
    	    return
    	}
	}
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
