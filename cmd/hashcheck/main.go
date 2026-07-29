package main

import (
    "fmt"
    "os"

    "github.com/0xeloanxiety/blockchain-go/blockchain"
)

func main() {
    if len(os.Args) > 1 && os.Args[1] == "wallets-first" {
        w, _ := blockchain.NewWallets()
        w.CreateWallet()
        w.SaveToFile("scratch.dat")
    }
    tx := blockchain.NewCoinbaseTX("1FH7donhSmW3vNN76467YuL7a2byTCSj7t", "fixed data")
    fmt.Printf("%-13s txid = %x\n", os.Args[1:], tx.ID)
}	