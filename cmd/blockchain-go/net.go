package main 

import (
    "encoding/gob"
    "fmt"
    "log"
    "net"

    "github.com/0xeloanxiety/blockchain-go/blockchain"
)

func listen(addr string, node *Node){
	ln,err:= net.Listen("tcp",addr)
	if err!=nil{
		log.Fatal(err)
	}

	defer ln.Close()
	fmt.Printf("[%s] listening on %s\n", node.Name, addr)
	for{
		conn,err:=ln.Accept()
		if err!=nil{
			continue
		}
		go handleConn(conn,node)
	}
}


func handleConn(conn net.Conn, node *Node){
	defer conn.Close()
	var blocks []*blockchain.Block
	if err:= gob.NewDecoder(conn).Decode(&blocks);err!=nil{
		fmt.Printf("[%s] bad frame from %s: %v\n", node.Name, conn.RemoteAddr(), err)
        return
	}

	if err := node.Chain.ReplaceChain(blocks); err != nil {
        fmt.Printf("[%s] rejected: %v\n", node.Name, err)
        return
    }

	fmt.Printf("[%s] reorged to height %d\n", node.Name, len(node.Chain.Blocks()))
}

func sendChain(peerAddress string, blocks []*blockchain.Block){
	conn,err:= net.Dial("tcp",peerAddress)
	if err!=nil{
		log.Fatalf("dial %s: %v (is the listener up?)", peerAddress, err)
	}

	defer conn.Close()
	if err:= gob.NewEncoder(conn).Encode(blocks);err!=nil{
		log.Fatal(err)
	}

	fmt.Printf("sent %d blocks to %s\n", len(blocks), peerAddress)
}

func runListen(){
	wallets,_:= blockchain.NewWallets()
	addr:= wallets.CreateWallet()
	wallets.SaveToFile("wallet.dat")
	fmt.Println("address A %v",addr)

	node := &Node{Name:"B",Chain:blockchain.CreateBlockchain(addr),Inbox:make(chan []*blockchain.Block,4)}
	fmt.Printf("[B] my recipient address: %s (height %d)\n", addr, len(node.Chain.Blocks()))
	listen(":3001", node)
}

func runDial() {
	fmt.Printf("hi")
    wallets, _ := blockchain.NewWallets()
    addrA := wallets.CreateWallet()
    addrB := wallets.CreateWallet()
    wallets.SaveToFile("wallet.dat")
	fmt.Println("address A %v",addrA)
    fmt.Println("address B %v",addrB)
    chain := blockchain.CreateBlockchain(addrA)

	//Building and mining an honest tx 
	honestTx:= blockchain.NewUTXOTransaction(addrA,addrB,10,chain)
	err:=chain.MineBlock([]*blockchain.Transaction{honestTx})
	if err!=nil{
		log.Fatal(err)
	}
	sendChain(":3001",chain.Blocks())

	// Attacker is able to manipulate the previous transaction by again building new blocks
	originalChain:= chain.Blocks()
	prefix:=originalChain[:len(originalChain)-1]
	tip := prefix[len(prefix)-1]

	b1 := blockchain.NewBlock([]*blockchain.Transaction{blockchain.NewCoinbaseTX(addrA, "rival-1")},tip.Hash)
    b2 := blockchain.NewBlock([]*blockchain.Transaction{blockchain.NewCoinbaseTX(addrA, "rival-2")},b1.Hash)

	badChain:=make([]*blockchain.Block,0,len(prefix)+2)
    badChain=append(badChain,prefix...)
    badChain=append(badChain,b1,b2)

	sendChain(":3001",badChain)
}