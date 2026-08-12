package main

import (
	"flag"
	"fmt"

	"github.com/0xeloanxiety/blockchain-go/blockchain"
)

func cmdCreateWallet(args []string) error {
	fs := flag.NewFlagSet("createWallet", flag.ExitOnError)
	g := register(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}

	wallets, err := blockchain.NewWallets(*g.wallet)
	if err != nil {
		return err
	}

	address := wallets.CreateWallet()
	if err := wallets.Save(); err != nil {
		return err
	}

	fmt.Printf("Your new address: %s\n", address)
	fmt.Printf("saved to %s\n", wallets.File())
	fmt.Printf("\nIt holds nothing yet. To fund it:  mine -to %s\n", address)
	return nil
}

func cmdListAddresses(args []string) error {
	fs := flag.NewFlagSet("listAddresses", flag.ExitOnError)
	g := register(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}

	wallets, err := blockchain.NewWallets(*g.wallet)
	if err != nil {
		return err
	}

	addresses := wallets.GetAddresses()
	if len(addresses) == 0 {
		fmt.Printf("No wallets in %s yet. Run createWallet first.\n", wallets.File())
		return nil
	}

	for _, address := range addresses {
		fmt.Println(address)
	}
	return nil
}
