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
    fmt.Println("  getBalance -address ADDRESS shows the balance of ADDRESS")
    fmt.Println("  printchain                  print all blocks of the blockchain")
	fmt.Println("  sendT -from ADDRESS -to ADDRESS -amount VALUE  from which ADDRESS, to which ADDRESS and how much AMOUNT")
	fmt.Println("  createWallet                  creates a new wallet")
	fmt.Println("  listAddresses               lists all the address created from wallet.dat")
}

func (cli *CLI) validateArgs() {
    if len(os.Args) < 2 {
        cli.printUsage()
        os.Exit(1)
    }
}

func (cli *CLI) getBalance(address string) {
    balance := 0
	pubKeyHash := blockchain.Base58Decode([]byte(address))
    pubKeyHash = pubKeyHash[1 : len(pubKeyHash)-4]
    UTXOs := cli.bc.FindUTXO(pubKeyHash)
    for _, out := range UTXOs {
        balance += out.Value
    }
    fmt.Printf("Balance of '%s': %d\n", address, balance)
}

func (cli *CLI) send(from, to string, amount int) {// adding block for a single transaction 
    tx := blockchain.NewUTXOTransaction(from, to, amount, cli.bc)
    err:=cli.bc.MineBlock([]*blockchain.Transaction{tx})
	if err!=nil{
		log.Fatal(err)
	}
    if err := cli.bc.SaveToDB(cli.db); err != nil {
        log.Fatal(err)
    }
    fmt.Println("Success!")
}

func (cli *CLI) addBlock(transactions []*blockchain.Transaction){
	err:=cli.bc.MineBlock(transactions)
	if err!=nil{
		log.Fatal(err)
	}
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

func (cli *CLI) createWallet(){
	wallets,err:=blockchain.NewWallets()
	if err!=nil{
		log.Fatal(err)
	}
	address:=wallets.CreateWallet()

	wallets.SaveToFile("wallet.dat")
	fmt.Printf("Your new address: %s\n",address)
}

func (cli *CLI) listAddresses() {
      wallets, err := blockchain.NewWallets()
      if err != nil {
        	log.Fatal(err)
      }
      addresses := wallets.GetAddresses()
      if len(addresses) == 0 {
            fmt.Println("No wallets yet. Run createWallet first.")
            return
      }
      for _, address := range addresses {
            fmt.Println(address)
      }
}

func (cli *CLI) Run(){
	cli.validateArgs()

	// addBlockCmd := flag.NewFlagSet("addblock", flag.ExitOnError)
	printChainCmd := flag.NewFlagSet("printchain", flag.ExitOnError)	
	getBalanceCmd:= flag.NewFlagSet("getBalance",flag.ExitOnError)
	sendTxCmd:=flag.NewFlagSet("sendT",flag.ExitOnError)
	createWalletCmd:=flag.NewFlagSet("createWallet",flag.ExitOnError)
	listAddressesCmd := flag.NewFlagSet("listAddresses", flag.ExitOnError)

	getBalanceData:=getBalanceCmd.String("address","","BalanceOf()")//flagName, defaultValue, description

	sendTxFrom:=sendTxCmd.String("from","","sending address")
	sendTxTo:= sendTxCmd.String("to","","recipient address")
	sendTxAmount:=sendTxCmd.Int("amount",0,"Value to Send")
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
	case "getBalance":
		err:=getBalanceCmd.Parse(os.Args[2:])
		if err!=nil{
			os.Exit(1)
		}
	case "sendT":
		err:=sendTxCmd.Parse(os.Args[2:])
		if err!=nil{
			os.Exit(1)
		}
	case "doubleS":
		err:=doubleSpendCmd.Parse(os.Args[2:])
		if err!=nil{
			os.Exit(1)
		}
	case "createWallet":
		err:=createWalletCmd.Parse(os.Args[2:])
		if err!=nil{
			os.Exit(1)
		}
	case "listAddresses":
		err:= listAddressesCmd.Parse(os.Args[2:])
		if err!=nil{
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

	if listAddressesCmd.Parsed(){
		cli.listAddresses()
	}

	if getBalanceCmd.Parsed(){
		if *getBalanceData==""{
			getBalanceCmd.Usage()
			os.Exit(1)
		}
		cli.getBalance(*getBalanceData)
	}

	if sendTxCmd.Parsed(){
		if *sendTxFrom == "" || *sendTxTo == "" || *sendTxAmount <= 0 {
			sendTxCmd.Usage()
			os.Exit(1)
		}
		cli.send(*sendTxFrom,*sendTxTo,*sendTxAmount)
	}

	if createWalletCmd.Parsed(){
		cli.createWallet()
	}
}