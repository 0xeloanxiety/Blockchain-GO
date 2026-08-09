package main

import (
	"fmt"
	"sync"
	"github.com/0xeloanxiety/blockchain-go/blockchain"

	bolt "go.etcd.io/bbolt"
)

type Node struct{
	mu sync.Mutex
	Name string
	Chain *blockchain.Blockchain
	DB *bolt.DB
	Pool  *blockchain.Mempool
	Inbox chan []*blockchain.Block
	quit chan struct{}
}

func (n *Node) Run() {
	for {
		select {
		case incoming:= <-n.Inbox:
			if err:=n.Chain.ReplaceChain(incoming);err!=nil{
				fmt.Printf("[%s] rejected: %v\n", n.Name, err)
			}else{
				fmt.Printf("[%s] reorged to height %d\n", n.Name, len(incoming))
			}
		case <-n.quit:
			return 
		}
	}
}	

func (n *Node) save() {
    if n.DB == nil {
        return
    }
    if err := n.Chain.SaveToDB(n.DB); err != nil {
        fmt.Printf("[%s] failed To Save: %v\n", n.Name, err)
    }
}

func Broadcast(peer *Node, chain []*blockchain.Block){
	peer.Inbox<- chain
}