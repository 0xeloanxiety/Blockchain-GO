// Command blockchain-go is the CLI entrypoint for the blockchain built in this project.
package main

import (
	"fmt"
	"log"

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
		bc = blockchain.NewBlockchain()
		bc.AddBlock("Second Block")
		bc.AddBlock("First Block")
	} else {
		bc.AddBlock("NewBlock")
	}

	if err := bc.SaveToDB(db); err != nil {
		log.Fatal(err)
	}

	for i, block := range bc.Blocks(){
		block.PrintHashAndPrevHash(int64(i))
	}

	validBlockchain:= bc.IsValid()
	fmt.Printf(" Validity of Blockchain: %v", validBlockchain)
}
