package main 

import (
    "encoding/gob"
    "fmt"
    "log"
    "net"
	"bytes"

    "github.com/0xeloanxiety/blockchain-go/blockchain"
)

type Message struct {
    Command string		// version,getBlocks,blocks,ack
    Height  int			// Command is set to version 
    TipHash []byte		// Command is set to version
    Blocks  []*blockchain.Block // set when Command is set to blocks
}

func tipOf(bc *blockchain.Blockchain) (int, []byte) {
    blocks := bc.Blocks()
    return len(blocks), blocks[len(blocks)-1].Hash
}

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
	enc:=gob.NewEncoder(conn)
	dec:=gob.NewDecoder(conn)

	var msg Message
	if err:= dec.Decode(&msg);err!=nil{
		fmt.Printf("[%s] bad frame: %v\n", node.Name, err)
        return
	}

	if msg.Command != "version" {
        fmt.Printf("[%s] expected version, got %q\n", node.Name, msg.Command)
        return
    }

	myHeight, myTip := tipOf(node.Chain)

	if myHeight==msg.Height{
		if bytes.Equal(myTip,msg.TipHash){
			fmt.Println("in sync")
			if err:= enc.Encode(Message{Command:"ack"});err!=nil{
				fmt.Printf("Error while encoding the reply: %v\n",err)
			}
		}else{
			fmt.Println("FORK at height N")
			if err:= enc.Encode(Message{Command:"ack"});err!=nil{
				fmt.Printf("Error while encoding the reply: %v\n",err)
			}
		}
		return
	}
	if myHeight>msg.Height{
		fmt.Println("peer is behind")
		if err:= enc.Encode(Message{Command:"ack"});err!=nil{
			fmt.Printf("Error while encoding the reply: %v\n",err)
		}
		return
	}
	if msg.Height>myHeight{
		if err:= enc.Encode(Message{Command:"getblocks"});err!=nil{
			fmt.Printf("Error while encoding the reply: %v\n",err)
		}
		var blocksMsg Message
		if err:= dec.Decode(&blocksMsg);err!=nil{
			fmt.Printf("[%s] bad frame: %v\n", node.Name, err)
        	return
		}
		
		if blocksMsg.Command=="blocks"{
			fmt.Println("Replacing Chain")
			node.Chain.ReplaceChain(blocksMsg.Blocks)
			newHeight, _ := tipOf(node.Chain)
			fmt.Printf("New Height after Replacing Chain: %v\n",newHeight)
			return 
		}
	}
}

func syncWith(peerAddr string, bc *blockchain.Blockchain){
	conn,err:=net.Dial("tcp",peerAddr)
	if err!=nil{
		log.Fatalf("dial %s: %v (is the listener up?)", peerAddr, err)
	}
	
	defer conn.Close()
	
	enc := gob.NewEncoder(conn)
	dec := gob.NewDecoder(conn)
	
	height,tip:=tipOf(bc)
	if err := enc.Encode(Message{Command: "version", Height: height, TipHash: tip}); err != nil {
		log.Fatal(err)
    }
	fmt.Printf("-> version{height:%d tip:%x}\n", height, tip[:4])
	
	var reply Message
	if err:=dec.Decode(&reply);err!=nil{
		log.Fatal(err)
	}
	
	fmt.Printf("<- %s\n",reply.Command)
	
	if reply.Command=="getblocks"{
		if err:= enc.Encode(Message{Command:"blocks",Blocks:bc.Blocks()});err!=nil{
			log.Fatal(err)
		}
		fmt.Printf("-> blocks{%d}\n", len(bc.Blocks()))
	}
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
	syncWith(":3001",chain)

	// Attacker is able to manipulate the previous transaction by again building new blocks
	// originalChain:= chain.Blocks()
	// prefix:=originalChain[:len(originalChain)-1]
	// tip := prefix[len(prefix)-1]

	// b1 := blockchain.NewBlock([]*blockchain.Transaction{blockchain.NewCoinbaseTX(addrA, "rival-1")},tip.Hash)
    // b2 := blockchain.NewBlock([]*blockchain.Transaction{blockchain.NewCoinbaseTX(addrA, "rival-2")},b1.Hash)

	// badChain:=make([]*blockchain.Block,0,len(prefix)+2)
    // badChain=append(badChain,prefix...)
    // badChain=append(badChain,b1,b2)

	// syncWith(":3001",badChain)
}