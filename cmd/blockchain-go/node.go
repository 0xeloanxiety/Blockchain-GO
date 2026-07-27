package main

import (
	"fmt"
	"sync"
	"github.com/0xeloanxiety/blockchain-go/blockchain"
)

type Node struct{
	mu sync.Mutex
	Name string
	Chain *blockchain.Blockchain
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

func Broadcast(peer *Node, chain []*blockchain.Block){
	peer.Inbox<- chain
}