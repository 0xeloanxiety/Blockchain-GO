package main 

import (
    "fmt"
    "log"
    "time"
	"github.com/0xeloanxiety/blockchain-go/blockchain"
)

func runSim(){
	wallets, err := blockchain.NewWallets()  
    if err != nil {
        log.Panic(err)
    }
    addrA := wallets.CreateWallet()   
    addrB := wallets.CreateWallet()   
    wallets.SaveToFile("wallet.dat") 

    bcA := blockchain.CreateBlockchain(addrA)
    nodeA := &Node{Name: "A", Chain: bcA, Inbox: make(chan []*blockchain.Block, 4)}

    bcB := blockchain.CreateBlockchain(addrB)
    nodeB := &Node{Name: "B", Chain: bcB, Inbox: make(chan []*blockchain.Block, 4)}

	go nodeA.Run()
	go nodeB.Run()

    // So first I need to build and mine a payment from addrA to addrB on Blockchain of NodeA

    honestTx:= blockchain.NewUTXOTransaction(addrA,addrB,10,nodeA.Chain)
    err1:=nodeA.Chain.MineBlock([]*blockchain.Transaction{honestTx})
	if err1!=nil{
		log.Fatal(err1)
	}
    Broadcast(nodeB,nodeA.Chain.Blocks())
    time.Sleep(300 * time.Millisecond)

    // building a longer chain that omits this one, basically directly making to coinbase tx
    // blocks:= nodeB.Chain.Blocks()
    honest := nodeB.Chain.Blocks()
    prefix := honest[:len(honest)-1]
    tip := prefix[len(prefix)-1]

    b1 := blockchain.NewBlock([]*blockchain.Transaction{blockchain.NewCoinbaseTX(addrA, "rival-1")},tip.Hash)
    b2 := blockchain.NewBlock([]*blockchain.Transaction{blockchain.NewCoinbaseTX(addrA, "rival-2")},b1.Hash)

    badChain:=make([]*blockchain.Block,0,len(prefix)+2)
    badChain=append(badChain,prefix...)
    badChain=append(badChain,b1,b2)

    Broadcast(nodeB,badChain)
    Broadcast(nodeA,badChain)
    time.Sleep(300 * time.Millisecond)

    blocksA:=nodeA.Chain.Blocks()
    blocksA[0].Nonce=2323

    fmt.Println("node B Nonce :",nodeB.Chain.Blocks()[0].Nonce)
    fmt.Printf("address A %v\n",addrA)
    fmt.Printf("address B %v\n",addrB)
}