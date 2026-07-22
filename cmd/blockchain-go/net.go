package main 

import (
    "encoding/gob"
    "fmt"
    "log"
    "net"
	"bytes"
	"errors"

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

func blocksAfter(bc *blockchain.Blockchain, hash []byte) ([]*blockchain.Block, bool) {
    blocks := bc.Blocks()
    for i, b := range blocks {
        if bytes.Equal(b.Hash, hash) {
            return blocks[i+1:], true
        }
    }
    return nil, false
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
		if err:= enc.Encode(Message{Command:"getblocks",TipHash:myTip});err!=nil{
			fmt.Printf("Error while encoding the reply: %v\n",err)
			return
		}
		var blocksMsg Message
		if err:= dec.Decode(&blocksMsg);err!=nil{
			fmt.Printf("[%s] bad frame: %v\n", node.Name, err)
        	return
		}
		
		if blocksMsg.Command=="chain"{
			fmt.Println("Replacing Chain")
			node.Chain.ReplaceChain(blocksMsg.Blocks)
			newHeight, _ := tipOf(node.Chain)
			fmt.Printf("New Height after Replacing Chain: %v\n",newHeight)
			return 
		}else{
			for _, b := range blocksMsg.Blocks {
				if err := node.Chain.AddBlock(b); err != nil{
					if errors.Is(err, blockchain.ErrOrphan){
						fmt.Printf("[%s] ORPHAN, dropping: %v\n", node.Name, err)
					}else{
						fmt.Printf("[%s] BAD BLOCK, disconnecting: %v\n", node.Name, err)
					}
					break
				}
			}
			h, _ := tipOf(node.Chain)
			fmt.Printf("[%s] height now %d\n", node.Name, h)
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
		if delta, ok := blocksAfter(bc, reply.TipHash); ok {
			// rev := make([]*blockchain.Block, len(delta))
			// for i, b := range delta {
       		// 	rev[len(delta)-1-i] = b
    		// }
			if err:= enc.Encode(Message{Command:"blocks",Blocks:delta});err!=nil{
				log.Fatal(err)
			}
			fmt.Printf("-> blocks{%d}  (delta, not the whole chain)\n", len(delta))
		}else{
			if err:= enc.Encode(Message{Command:"chain",Blocks:bc.Blocks()});err!=nil{
				log.Fatal(err)
			}
        	fmt.Printf("-> chain{%d}  (fallback: no common tip)\n", len(bc.Blocks()))		
		}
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
	syncWith(":3001",chain)// here the listening node will request for the whole chain

	for i := 1; i <= 2; i++ {
        tx := blockchain.NewCoinbaseTX(addrA, fmt.Sprintf("extra-%d", i))
        if err := chain.MineBlock([]*blockchain.Transaction{tx}); err != nil {
            log.Fatal(err)
        }
    }

	syncWith(":3001", chain)// this time listening node will request `blocks` and not the whole chain since before these 2 blocks the listening node was already in sync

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