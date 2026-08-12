package main

import (
	"bytes"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/0xeloanxiety/blockchain-go/blockchain"
)

func cmdMine(args []string) error {
	fs := flag.NewFlagSet("mine", flag.ExitOnError)
	to := fs.String("to", "", "address to pay the block reward to")
	g := register(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := requireAddress("to", *to); err != nil {
		return err
	}

	bc, db, err := openChainDB(*g.db)
	if err != nil {
		return err
	}
	defer db.Close()

	height := len(bc.Blocks())
	coinbase := blockchain.NewMinerCoinbaseTX(*to, height)
	if err := bc.MineBlock([]*blockchain.Transaction{coinbase}); err != nil {
		return fmt.Errorf("mining: %w", err)
	}
	if err := bc.SaveToDB(db); err != nil {
		return err
	}

	tip := bc.Blocks()[height]
	fmt.Printf("mined block %d  hash %x\n", height, tip.Hash[:8])
	fmt.Printf("reward: %d coins to %s\n", coinbase.Vout[0].Value, *to)
	return nil
}

// cmdSend builds a signed transaction and then either mines it into the local
// chain, or hands it to a running node with -peer and lets that node's miner
// pick it up.
func cmdSend(args []string) error {
	fs := flag.NewFlagSet("sendT", flag.ExitOnError)
	from := fs.String("from", "", "sending address (must be in the wallet file)")
	to := fs.String("to", "", "recipient address")
	amount := fs.Int("amount", 0, "how much to send")
	peer := fs.String("peer", "", "broadcast to this node instead of mining locally")
	g := register(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := requireAddress("from", *from); err != nil {
		return err
	}
	if err := requireAddress("to", *to); err != nil {
		return err
	}
	if *amount <= 0 {
		return fmt.Errorf("-amount must be positive, got %d", *amount)
	}

	wallets, err := blockchain.NewWallets(*g.wallet)
	if err != nil {
		return err
	}
	sender, err := wallets.GetWallet(*from)
	if err != nil {
		return err
	}

	bc, db, err := openChainDB(*g.db)
	if err != nil {
		return err
	}
	defer db.Close()

	tx, err := blockchain.NewUTXOTransaction(sender, *to, *amount, bc)
	if err != nil {
		return err
	}

	if *peer != "" {
		fmt.Printf("broadcasting tx %x to %s\n", tx.ID[:4], *peer)
		if err := sendTxs(*peer, bc, tx); err != nil {
			return err
		}
		fmt.Println("sent. the peer's miner will pick it up on its next round.")
		return nil
	}

	if err := bc.MineBlock([]*blockchain.Transaction{tx}); err != nil {
		return fmt.Errorf("mining: %w", err)
	}
	if err := bc.SaveToDB(db); err != nil {
		return err
	}

	fmt.Printf("mined block %d with tx %x\n", len(bc.Blocks())-1, tx.ID[:4])
	fmt.Printf("%s -> %s : %d\n", *from, *to, *amount)
	return nil
}

func cmdGetBalance(args []string) error {
	fs := flag.NewFlagSet("getBalance", flag.ExitOnError)
	address := fs.String("address", "", "address to total up")
	g := register(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := requireAddress("address", *address); err != nil {
		return err
	}

	pubKeyHash, err := blockchain.AddressToPubKeyHash(*address)
	if err != nil {
		return err
	}

	bc, db, err := openChainDB(*g.db)
	if err != nil {
		return err
	}
	defer db.Close()

	fmt.Printf("Balance of '%s': %d\n", *address, bc.Balance(pubKeyHash))
	return nil
}

// this shows your CASH notes you current hold
func cmdUTXOs(args []string) error {
	fs := flag.NewFlagSet("utxos", flag.ExitOnError)
	address := fs.String("address", "", "address whose outputs to list")
	g := register(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := requireAddress("address", *address); err != nil {
		return err
	}

	pubKeyHash, err := blockchain.AddressToPubKeyHash(*address)
	if err != nil {
		return err
	}

	bc, db, err := openChainDB(*g.db)
	if err != nil {
		return err
	}
	defer db.Close()

	utxos := bc.FindUTXOs(pubKeyHash)
	if len(utxos) == 0 {
		fmt.Printf("%s owns no unspent outputs. Try: mine -to %s\n", *address, *address)
		return nil
	}

	fmt.Printf("unspent outputs owned by %s\n\n", *address)
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "  TRANSACTION\tINDEX\tVALUE")
	total := 0
	for _, utxo := range utxos {
		fmt.Fprintf(w, "  %x\t%d\t%d\n", utxo.TxID, utxo.Index, utxo.Out.Value)
		total += utxo.Out.Value
	}
	w.Flush()
	fmt.Printf("\n%d output(s), %d coins total\n", len(utxos), total)
	fmt.Printf("\nInspect one with:  printtx -id TRANSACTION\n")
	return nil
}

func cmdPrintChain(args []string) error {
	fs := flag.NewFlagSet("printchain", flag.ExitOnError)
	g := register(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}

	bc, db, err := openChainDB(*g.db)
	if err != nil {
		return err
	}
	defer db.Close()

	for i, block := range bc.Blocks() {
		block.PrintHashAndPrevHash(int64(i))
		for _, tx := range block.Transactions {
			kind := "tx      "
			if tx.IsCoinbase() {
				kind = "coinbase"
			}
			fmt.Printf("  %s %x  (%d in, %d out)\n", kind, tx.ID, len(tx.Vin), len(tx.Vout))
		}
		fmt.Println()
	}

	fmt.Printf("Validity of Blockchain: %t\n", bc.IsValid())
	return nil
}

// findTxByPrefix resolves a full or partial hex transaction ID, so that an ID
// copied from a truncated log line still works.
func findTxByPrefix(bc *blockchain.Blockchain, prefix string) (blockchain.Transaction, error) {
	prefix = strings.ToLower(prefix)
	if strings.Trim(prefix, "0123456789abcdef") != "" {
		return blockchain.Transaction{}, fmt.Errorf("-id must be hex, got %q", prefix)
	}

	var matches []blockchain.Transaction
	for _, block := range bc.Blocks() {
		for _, tx := range block.Transactions {
			if strings.HasPrefix(hex.EncodeToString(tx.ID), prefix) {
				matches = append(matches, *tx)
			}
		}
	}

	switch len(matches) {
	case 0:
		return blockchain.Transaction{}, fmt.Errorf("no transaction in this chain has an ID starting with %s", prefix)
	case 1:
		return matches[0], nil
	default:
		return blockchain.Transaction{}, fmt.Errorf("%d transactions start with %s, give more characters", len(matches), prefix)
	}
}

func cmdPrintTx(args []string) error {
	fs := flag.NewFlagSet("printtx", flag.ExitOnError)
	id := fs.String("id", "", "transaction ID in hex; a unique prefix is enough")
	g := register(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *id == "" {
		return fmt.Errorf("-id is required")
	}

	bc, db, err := openChainDB(*g.db)
	if err != nil {
		return err
	}
	defer db.Close()

	tx, err := findTxByPrefix(bc, *id)
	if err != nil {
		return err
	}

	fmt.Printf("transaction %x\n", tx.ID)
	fmt.Printf("coinbase: %t\n\n", tx.IsCoinbase())

	fmt.Println("inputs:")
	for i, vin := range tx.Vin {
		if tx.IsCoinbase() {
			fmt.Printf("  %d: coinbase, data %q\n", i, vin.PubKey)
			continue
		}
		fmt.Printf("  %d: spends %x index %d\n", i, vin.Txid, vin.Vout)
		fmt.Printf("     signature %x\n", vin.Signature)
	}

	fmt.Println("\noutputs:")
	for i, vout := range tx.Vout {
		fmt.Printf("  %d: %d coins locked to pubKeyHash %x\n", i, vout.Value, vout.PubKeyHash)
	}
	return nil
}

// cmdStatus is the quick "what am I looking at" for a database file.
func cmdStatus(args []string) error {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	g := register(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}

	bc, db, err := openChainDB(*g.db)
	if err != nil {
		return err
	}
	defer db.Close()

	blocks := bc.Blocks()
	tip := blocks[len(blocks)-1]

	shared := "matches the shared genesis"
	if !bytes.Equal(bc.GenesisHash(), blockchain.GenesisBlock().Hash) {
		shared = "DIFFERENT from the shared genesis: nodes will reject this chain"
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(w, "database\t%s\n", *g.db)
	fmt.Fprintf(w, "height\t%d\n", len(blocks))
	fmt.Fprintf(w, "tip\t%x\n", tip.Hash)
	fmt.Fprintf(w, "genesis\t%x\t(%s)\n", bc.GenesisHash(), shared)
	fmt.Fprintf(w, "valid\t%t\n", bc.IsValid())
	return w.Flush()
}
