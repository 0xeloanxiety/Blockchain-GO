// Command blockchain-go is the CLI entrypoint for the blockchain built in this project.
package main

import (
	"log"
	"fmt"
	"os"
	"flag"

	"github.com/0xeloanxiety/blockchain-go/blockchain"
	bolt "go.etcd.io/bbolt"
)

func main() {
	if len(os.Args) > 1 {
    	switch os.Args[1] {
    	case "listen":
    		listenCmd := flag.NewFlagSet("listen", flag.ExitOnError)
    		port := listenCmd.String("port", "3001", "port to listen on")
    		name := listenCmd.String("name", "B", "node name for log lines")
			dbPath := listenCmd.String("db", "", "path to the node's db file (empty = memory only)")
    		deaf := listenCmd.Bool("deaf", false, "skip genesis check (rogue listener)")
			peers:= listenCmd.String("peers","","comma-seperated peer addresses")
    		listenCmd.Parse(os.Args[2:])
    		runListen(*port, *name, *peers,*dbPath,*deaf)
    		return
		case "dial":
		    dialCmd := flag.NewFlagSet("dial", flag.ExitOnError)
		    peer := dialCmd.String("peer", "localhost:3001", "address of the peer to dial")
		    name := dialCmd.String("name", "A", "node name for log lines")
		    rogue := dialCmd.Bool("rogue", false, "run on a rogue/forked genesis")
			attack:= dialCmd.Bool("attack",false,"runs an attack");
		    dialCmd.Parse(os.Args[2:])
		    runDial(*peer, *name, *rogue,*attack)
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
