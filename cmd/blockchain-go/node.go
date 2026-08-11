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
}

func (n *Node) save() {
    if n.DB == nil {
        return
    }
    if err := n.Chain.SaveToDB(n.DB); err != nil {
        fmt.Printf("[%s] failed To Save: %v\n", n.Name, err)
    }
}