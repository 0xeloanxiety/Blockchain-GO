package main 

import (
	"fmt"
	"log"
	"flag"
	"os"
	"github.com/0xeloanxiety/blockchain-go/blockchain"

	bolt "go.etcd.io/bbolt"
)

type CLI struct {
	bc *blockchain.Blockchain
	db *bolt.DB
}

func (cli *CLI) printUsage() {
    fmt.Println("Usage:")
    fmt.Println("  addblock -data BLOCK_DATA   add a block to the blockchain")
    fmt.Println("  printchain                  print all blocks of the blockchain")
}

func (cli *CLI) validateArgs() {
    if len(os.Args) < 2 {
        cli.printUsage()
        os.Exit(1)
    }
}

func (cli *CLI) addBlock(transactions []*blockchain.Transaction){
	cli.bc.MineBlock(transactions)
	if err:= cli.bc.SaveToDB(cli.db);err!=nil{
		log.Fatal(err)
	}
	fmt.Println("SUCCESS");
}

func (cli *CLI) printChain(){
	for i,block:=range cli.bc.Blocks(){
		block.PrintHashAndPrevHash(int64(i))
	}
	validBlockchain:= cli.bc.IsValid()
	fmt.Printf(" Validity of Blockchain: %t", validBlockchain)
}

func (cli *CLI) Run(){
	cli.validateArgs()

	// addBlockCmd := flag.NewFlagSet("addblock", flag.ExitOnError)
	printChainCmd := flag.NewFlagSet("printchain", flag.ExitOnError)	

	// addBlockData := addBlockCmd.String("data", "", "Block data")

	switch os.Args[1]{
	// case "addblock":
	// 	err:=addBlockCmd.Parse(os.Args[2:])
	// 	if err!=nil{
	// 		os.Exit(1)
	// 	}
	case "printchain":
		err:=printChainCmd.Parse(os.Args[2:])
		if err!=nil {
			os.Exit(1)
		}
	default:
		cli.printUsage();
		os.Exit(1)
	}
	
	// if addBlockCmd.Parsed(){
	// 	if *addBlockData==""{
	// 		addBlockCmd.Usage()
	// 		os.Exit(1)
	// 	}
	// 	cli.addBlock(*addBlockData)
	// }

	if printChainCmd.Parsed(){
		cli.printChain()
	}
}