package main 

import (
    "encoding/gob"
    "fmt"
    "log"
    "net"
	"bytes"
	"errors"
	"io"
	"time"

    "github.com/0xeloanxiety/blockchain-go/blockchain"
	bolt "go.etcd.io/bbolt"
)

type Message struct {
    Command string		// version,getBlocks,blocks,ack
    Height  int			// Command is set to version 
    TipHash []byte		// Command is set to version
    Blocks  []*blockchain.Block // set when Command is set to blocks
	Locator [][]byte	// set when Command is set to getblocks
	Tx      *blockchain.Transaction // set when Command is set to "tx"
	Genesis []byte   // set when Command is "version" in the handshake message
}

func tipOf(bc *blockchain.Blockchain) (int, []byte) {
    blocks := bc.Blocks()
    return len(blocks), blocks[len(blocks)-1].Hash
}

func versionMsg(bc *blockchain.Blockchain) Message {
    height, tip := tipOf(bc)
    return Message{Command: "version", Height: height, TipHash: tip, Genesis: bc.GenesisHash()}
}

func printChain(name string, bc *blockchain.Blockchain){
	fmt.Printf("%s chain:", name)
	for i,b:=range bc.Blocks(){
		spends:=0
		for _,tx:= range b.Transactions{
			if !tx.IsCoinbase(){
				spends++
			}
		}
		if spends>0{
            fmt.Printf(" %d: %x(%d tx)", i, b.Hash[:4], spends)
		}else{
            fmt.Printf(" %d: %x", i, b.Hash[:4])
		}
	}
	fmt.Println()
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

func answerGetblocks(enc *gob.Encoder, bc *blockchain.Blockchain, locator [][]byte) bool {
	delta, ancestor, err := findDelta(bc, locator)
  	if err != nil {
    	fmt.Printf("could not copy blocks: %v\n", err)
    	    return false
    }
	return sendDelta(enc, delta, ancestor)
}

func handleTx(node *Node, msg Message){
	if msg.Tx==nil{
		fmt.Printf("[%s] tx message with no transaction\n",node.Name)
		return 
	}
	
	node.mu.Lock()
	err:= node.Pool.Add(msg.Tx,node.Chain)
	node.mu.Unlock()

	if err!=nil{
		fmt.Printf("[%s] txID: %x REJECTED with error: %v\n", node.Name, msg.Tx.ID[:4], err)
		return 
	}

	fmt.Printf("[%s] txID %x accepted, mempool Size=%d\n", node.Name, msg.Tx.ID[:4], node.Pool.Size())
}

func sendTxs(peerAddr string, bc *blockchain.Blockchain, txs ...*blockchain.Transaction) error {
    conn, err := net.Dial("tcp", peerAddr)
    if err != nil {
        return fmt.Errorf("dial %s: %w (is the node running?)", peerAddr, err)
    }
    defer conn.Close()

    enc := gob.NewEncoder(conn)
    dec := gob.NewDecoder(conn)

    height, tip := tipOf(bc)
    if err := enc.Encode(versionMsg(bc)); err != nil {
        return err
    }

	fmt.Printf("-> version{height:%d tip:%x genesis:%x}\n", height, tip[:4], bc.GenesisHash()[:4])

    var reply Message
    if err := dec.Decode(&reply); err != nil {
        return err
    }
    fmt.Printf("<- %s\n", reply.Command)

	if reply.Command == "reject" {
    	return fmt.Errorf("peer rejected us (genesis mismatch)")
	}

	if !bytes.Equal(reply.Genesis, bc.GenesisHash()) {
    	return fmt.Errorf("peer genesis %x != our %x", reply.Genesis[:4], bc.GenesisHash()[:4])
	}

	if reply.Command == "getblocks" {
		if !answerGetblocks(enc, bc, reply.Locator) {
			return fmt.Errorf("failed to answer peer's getblocks")
		}
	} else if reply.Command != "ack" {
		return fmt.Errorf("unexpected reply %q to version", reply.Command)
	}

    for _, tx := range txs {
        if err := enc.Encode(Message{Command: "tx", Tx: tx}); err != nil {
            return err
        }
        fmt.Printf("-> tx{%x}\n", tx.ID[:4])
    }
    return nil
}

func listen(addr string, node *Node,skipCheck bool){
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
		go handleConn(conn,node,skipCheck)
	}
}

func handleVersion(enc *gob.Encoder, dec *gob.Decoder, node *Node, msg Message, skipCheck bool){
	node.mu.Lock()
	myHeight, myTip := tipOf(node.Chain)
	myGenesis:= node.Chain.GenesisHash()
	locator:=node.Chain.Locator()
	node.mu.Unlock()

	if !skipCheck && !bytes.Equal(msg.Genesis,myGenesis){
		fmt.Printf("[%s] REJECTED: peer genesis %x != our %x\n", node.Name, msg.Genesis, myGenesis)
        enc.Encode(Message{Command: "reject"})
        return
	}

	if myHeight==msg.Height{
		if bytes.Equal(myTip,msg.TipHash){
			fmt.Printf("[%s] in sync\n",node.Name)
			if err:= enc.Encode(Message{Command:"ack",Genesis:myGenesis,Height:myHeight,TipHash:myTip});err!=nil{
				fmt.Printf("Error while encoding the reply: %v\n",err)
			}
		}else{
			fmt.Printf("[%s] FORK at height N\n",node.Name)
			if err:= enc.Encode(Message{Command:"ack",Genesis:myGenesis,Height:myHeight,TipHash:myTip});err!=nil{
				fmt.Printf("Error while encoding the reply: %v\n",err)
			}
		}
		return
	}
	if myHeight>msg.Height{
		fmt.Printf("[%s] peer is behind\n",node.Name)
		if err:= enc.Encode(Message{Command:"ack",Genesis:myGenesis,Height:myHeight,TipHash:myTip});err!=nil{
			fmt.Printf("Error while encoding the reply: %v\n",err)
		}
		return
	}
	if msg.Height>myHeight{
		if err:= enc.Encode(Message{Command:"getblocks",Locator:locator,Genesis:myGenesis});err!=nil{
			fmt.Printf("Error while encoding the reply: %v\n",err)
			return
		}
		var blocksMsg Message
		if err:= dec.Decode(&blocksMsg);err!=nil{
			fmt.Printf("[%s] bad frame: %v\n", node.Name, err)
        	return
		}

		if blocksMsg.Command!="blocks"{
			fmt.Printf("[%s] unexpected reply %q to getblocks, ignoring\n", node.Name, blocksMsg.Command)
    		return
		}
		delta := blocksMsg.Blocks
		applyDelta(node,delta)

	}
}

func applyDelta(node *Node, delta []*blockchain.Block){
	if len(delta)==0{
		return
	}

	node.mu.Lock()
	defer node.mu.Unlock()

	heightBefore,myTip := tipOf(node.Chain)
	before := node.Chain.Blocks()
	if bytes.Equal(delta[0].PrevBlockHash,myTip){
		for _, b := range delta {
			if err := node.Chain.AddBlock(b); err != nil{
				if errors.Is(err, blockchain.ErrOrphan){
					fmt.Printf("[%s] ORPHAN, dropping: %v\n", node.Name, err)
				}else{
					fmt.Printf("[%s] BAD BLOCK, disconnecting: %v\n", node.Name, err)
				}
				break
			}
		}
	}else{
		if err:= node.Chain.AdoptBranch(delta);err!=nil{
			if errors.Is(err, blockchain.ErrNotLonger){
				fmt.Printf("[%s] side branch ignored (ours is still longest)\n", node.Name)
			}
			fmt.Printf("[%s] branch rejected: %v\n", node.Name, err)
		}else{
			heightAfter,_:= tipOf(node.Chain)
			fmt.Printf("[%s] REORG: height %d -> %d\n", node.Name, heightBefore, heightAfter)
			readded, evicted := node.Pool.Reconcile(before, node.Chain)
			fmt.Printf("[%s] mempool after reorg: %d re-added, %d evicted, size=%d\n",
            node.Name, readded, evicted, node.Pool.Size())
		}
	}
	node.save()
	printChain(node.Name, node.Chain)
}

func findDelta(bc *blockchain.Blockchain, locator [][]byte) ([]*blockchain.Block, int, error){
	for _,hash:= range locator{
		if i:=bc.FindBlock(hash);i>=0{
			delta,err:=blockchain.CopyBlocks(bc.Blocks()[i+1:])
			if err!=nil{
				return nil,0,err
			}
			fmt.Printf("-> blocks{%d}  (common ancestor at height %d)\n", len(delta), i)
			return delta,i,nil
		}
	}
	fmt.Println("-> no common ancestor found in locator, disconnecting")
	return nil,-1,nil
}

func sendDelta(enc *gob.Encoder, delta []*blockchain.Block, ancestor int) bool{
	if ancestor==-1{
		return false;
	}
	err:= enc.Encode(Message{Command:"blocks",Blocks:delta})
	return err==nil
}

func peerLoop(node *Node,peers []string){
	for range time.Tick(4*time.Second){
		for _,addr:=range peers{
			syncWith(addr,node)
		}
	}
}

func minerLoop(node *Node){
	for range time.Tick(5*time.Second){
		node.mu.Lock()
		txs:=node.Pool.Take(2)
		if len(txs) == 0 {
			node.mu.Unlock()
            continue
        }

		if err := node.Chain.MineBlock(txs); err != nil {
			node.mu.Unlock()
            fmt.Printf("[%s] mining failed: %v\n", node.Name, err)
            continue
        }

		node.Pool.Remove(txs)
		node.save()
		fmt.Printf("[%s] MINED a block with %d tx, mempool Size=%d\n", node.Name, len(txs), node.Pool.Size())
		printChain(node.Name, node.Chain)
		node.mu.Unlock()
	}
}


func handleConn(conn net.Conn, node *Node,skipCheck bool){
	defer conn.Close()
	enc:=gob.NewEncoder(conn)
	dec:=gob.NewDecoder(conn)

	for{
		var msg Message
		if err:= dec.Decode(&msg);err!=nil{
			if errors.Is(err,io.EOF){//when will this error actually be there, and doesn't this blocks 
				return
			}
			fmt.Printf("[%s] bad frame: %v\n", node.Name, err)
			return
		}

		switch msg.Command{
		case "version":
			handleVersion(enc,dec,node,msg,skipCheck)
		case "tx":
			handleTx(node,msg)
		case "getblocks":
			node.mu.Lock()
			delta,ancestor,err:=findDelta(node.Chain,msg.Locator)
			node.mu.Unlock()
			if err!=nil{
				return
			}
			ok:= sendDelta(enc,delta,ancestor)
			if !ok{
				return
			}
		default:
			fmt.Printf("[%s] unknown command %q, ignoring\n", node.Name, msg.Command)
		}
	}
}

func syncWith(peerAddr string, node *Node){
	conn,err:=net.Dial("tcp",peerAddr)
	if err!=nil{
		fmt.Printf("dial %s: %v (is the listener up?)\n", peerAddr, err)
		return
	}
	
	defer conn.Close()
	
	enc := gob.NewEncoder(conn)
	dec := gob.NewDecoder(conn)

	node.mu.Lock()
	height,tip:=tipOf(node.Chain)
	myGenesis:=node.Chain.GenesisHash()
	ver:=versionMsg(node.Chain)
	node.mu.Unlock()
	
	if err := enc.Encode(ver); err != nil {
		log.Fatal(err)
    }
	fmt.Printf("-> version{height:%d tip:%x genesis:%x}\n", height, tip[:4], myGenesis[:4])
	
	var reply Message
	if err:=dec.Decode(&reply);err!=nil{
		log.Fatal(err)
	}
	fmt.Printf("<- %s\n",reply.Command)

	if reply.Command == "reject" {
    	fmt.Printf("<- reject (genesis mismatch, disconnecting)\n")
    	return
	}

	if !bytes.Equal(reply.Genesis, myGenesis) {
    	fmt.Printf("<- peer genesis %x != our %x, disconnecting\n", reply.Genesis[:4], myGenesis[:4])
    	return
	}
	
	if reply.Command=="getblocks"{
		node.mu.Lock()
		delta,ancestor,err:=findDelta(node.Chain,reply.Locator)
		node.mu.Unlock()
		if err!=nil{
			return
		}
		ok:= sendDelta(enc,delta,ancestor)
		if !ok{
			return
		}
		return
	}

	if reply.Command=="ack" && reply.Height>height{
		fmt.Printf("[%s] behind: peer height %d > ours %d, pulling\n", node.Name, reply.Height, height)

		node.mu.Lock()
		locator:= node.Chain.Locator()
		node.mu.Unlock()

		if err:= enc.Encode(Message{Command:"getblocks",Locator:locator,Genesis:myGenesis});err!=nil{
			log.Fatal(err)
		}
		var blockMsg Message
		if err:= dec.Decode(&blockMsg);err!=nil{
			log.Fatal(err)
		}

		if blockMsg.Command!="blocks"{
			fmt.Printf("syncWith:[%s] unexpected reply %q to getblocks, ignoring\n", node.Name, blockMsg.Command)
    		return
		}
		applyDelta(node,blockMsg.Blocks)
	}
}

func runListen(port, name, dbPath, walletPath string, peers []string, deaf bool) error {
	chain, db, err := openChain(dbPath, name, deaf)
	if err != nil {
		return err
	}
	if db != nil {
		defer db.Close()
	}

	if chain == nil {
		if deaf {
			wallets, err := blockchain.NewWallets(walletPath)
			if err != nil {
				return err
			}
			addr := wallets.CreateWallet()
			if err := wallets.Save(); err != nil {
				return err
			}
			chain = blockchain.CreateBlockchain(addr)
			fmt.Printf("%s DEAF: running on a ROGUE network, skipping its own genesis check\n", name)
		} else {
			chain = blockchain.NewBlockchain()
		}
	}
	node := &Node{Name: name, Chain: chain, DB: db, Pool: blockchain.NewMempool()}
	fmt.Printf("%s genesis %x (height %d)\n", name, node.Chain.GenesisHash()[:4], len(node.Chain.Blocks()))
	node.save() // we don't put a lock around here as till this point no go-routine has started, so we can put the lock here.

	go minerLoop(node)
	if len(peers) > 0 {
		go peerLoop(node, peers)
	}
	listen(":"+port, node, deaf)
	return nil
}

func openChain(dbPath, name string, deaf bool) (*blockchain.Blockchain, *bolt.DB, error) {
    if dbPath == "" {
        return nil, nil, nil
    }
    db, err := bolt.Open(dbPath, 0600, nil)
    if err != nil {
        return nil, nil, fmt.Errorf("open %s: %w", dbPath, err)
    }

	bc,err:=blockchain.LoadFromDB(db)
	if err!=nil {
		fmt.Printf("[%s] %s has no chain yet, starting from genesis\n", name, dbPath)
		return nil,db,nil
	}

	isValid:= bc.IsValid()
	if !isValid{
		db.Close()
		return nil, nil, fmt.Errorf("[%s] chain in %s is invalid, refusing to start", name, dbPath)
	}

	genesisHash:= bc.GenesisHash()
	if !deaf && !bytes.Equal(genesisHash,blockchain.GenesisBlock().Hash){
		db.Close()
		return nil, nil, fmt.Errorf("[%s] chain in %s has genesis %x, but ours is %x",name,dbPath,genesisHash[:4],blockchain.GenesisBlock().Hash[:4])
	}

	height,_:=tipOf(bc)
	fmt.Printf("[%s] loaded %s at height %d\n", name, dbPath, height)

	return bc,db,nil
}

func runDial(peerAddr, name, walletPath string, rogue, attack bool) error {
    wallets, err := blockchain.NewWallets(walletPath)
    if err != nil {
        return err
    }
    addrA := wallets.CreateWallet()
    addrB := wallets.CreateWallet()
	addrC := wallets.CreateWallet()

    if err := wallets.Save(); err != nil {
        return err
    }
	fmt.Printf("address A %v\n",addrA)
    fmt.Printf("address B %v\n",addrB)
	fmt.Printf("address C %v\n",addrC)

    var chain *blockchain.Blockchain
    if rogue {
        chain = blockchain.CreateBlockchain(addrA)
        fmt.Printf("%s running on a ROGUE network\n",name)
    } else {
        chain = blockchain.NewBlockchain()
	}

	node := &Node{Name: name, Chain:chain, Pool: blockchain.NewMempool()}
	//Building and mining an honest tx
	honestTx:= blockchain.NewCoinbaseTX(addrA,"t1")
	if err:=chain.MineBlock([]*blockchain.Transaction{honestTx}); err!=nil{
		return err
	}
	syncWith(peerAddr,node)

	walletA, err := wallets.GetWallet(addrA)
	if err != nil {
		return err
	}
    tx1, err := blockchain.NewUTXOTransaction(walletA, addrB, 10, chain)
    if err != nil {
        return err
    }
    tx2, err := blockchain.NewUTXOTransaction(walletA, addrC, 7, chain)
    if err != nil {
        return err
    }
	fmt.Printf("%s tx1=%x (A->B 10)  tx2=%x (A->C 7)\n",name, tx1.ID[:4], tx2.ID[:4])

	if err := sendTxs(peerAddr, chain, tx1, tx2, tx1); err != nil {
		return err
	}
	printChain(name, chain)

	if attack {
    	fmt.Printf("[%s] waiting for the peer to mine those txs...\n", name)
    	time.Sleep(8 * time.Second)
    	syncWith(peerAddr, node) // pull whatever the peer mined
    	printChain(name, chain)

    	original := chain.Blocks()
    	prefix := original[:len(original)-1] // drop the peer's newest block
    	tip := prefix[len(prefix)-1]
    	b1 := blockchain.NewBlock([]*blockchain.Transaction{blockchain.NewCoinbaseTX(addrA, "rival-1")}, tip.Hash)
    	b2 := blockchain.NewBlock([]*blockchain.Transaction{blockchain.NewCoinbaseTX(addrA, "rival-2")}, b1.Hash)

    	rival := make([]*blockchain.Block, 0, len(prefix)+2)
    	rival = append(rival, prefix...)
    	rival = append(rival, b1, b2)
    	if err := chain.ReplaceChain(rival); err != nil {
    	    return err
    	}
    	fmt.Printf("[%s] built a rival branch of height %d, forking at height %d\n", name, len(rival), len(prefix)-1)
    	printChain(name, chain)
    	syncWith(peerAddr, node) // push it
	}
	return nil
}