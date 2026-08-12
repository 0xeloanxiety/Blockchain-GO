package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/0xeloanxiety/blockchain-go/blockchain"
	bolt "go.etcd.io/bbolt"
)

type command struct {
	name    string
	args    string
	summary string
	run     func(args []string) error
}

func commands() []command {
	return []command{
		{"createWallet", "", "create a new key pair and print its address", cmdCreateWallet},
		{"listAddresses", "", "list every address in the wallet file", cmdListAddresses},
		{"mine", "-to ADDRESS", "mine a block paying the reward to ADDRESS", cmdMine},
		{"sendT", "-from A -to B -amount N", "send coins; mines locally unless -peer is given", cmdSend},
		{"getBalance", "-address ADDRESS", "total spendable by ADDRESS", cmdGetBalance},
		{"utxos", "-address ADDRESS", "each unspent output ADDRESS owns, separately", cmdUTXOs},
		{"printchain", "", "every block, oldest first", cmdPrintChain},
		{"printtx", "-id TXID", "one transaction's inputs and outputs", cmdPrintTx},
		{"status", "", "height, tip, genesis and validity of a chain", cmdStatus},
		{"listen", "-port N [-peers A,B]", "run a node that accepts connections", cmdListen},
		{"dial", "-peer HOST:PORT", "run the scripted demo client against a node", cmdDial},
	}
}

func Run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return flag.ErrHelp
	}

	name := strings.ToLower(args[0])
	for _, c := range commands() {
		if strings.ToLower(c.name) == name {
			return c.run(args[1:])
		}
	}

	fmt.Fprintf(os.Stderr, "unknown command %q\n\n", args[0])
	printUsage()
	return flag.ErrHelp
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage: blockchain-go COMMAND [flags]")
	fmt.Fprintln(os.Stderr)

	w := tabwriter.NewWriter(os.Stderr, 0, 0, 2, ' ', 0)
	for _, c := range commands() {
		fmt.Fprintf(w, "  %s\t%s\t%s\n", c.name, c.args, c.summary)
	}
	//tabwriter.Writer doesn't write anything to the underlying os.Stderr immediately, w.Flush() triggers that
	w.Flush()

	fmt.Fprintln(os.Stderr, "\nShared flags:")
	fmt.Fprintln(os.Stderr, "  -db PATH      chain database    (default blockchain.db, or $BCGO_DB)")
	fmt.Fprintln(os.Stderr, "  -wallet PATH  wallet file       (default wallet.dat, or $BCGO_WALLET)")
	fmt.Fprintln(os.Stderr, "\nRun `blockchain-go COMMAND -h` for a command's own flags.")
}

type globals struct {
	db     *string
	wallet *string
}

func register(fs *flag.FlagSet) *globals {
	return &globals{
		db:     fs.String("db", envOr("BCGO_DB", "blockchain.db"), "path to the chain database"),
		wallet: fs.String("wallet", envOr("BCGO_WALLET", blockchain.DefaultWalletFile), "path to the wallet file"),
	}
}

func registerNode(fs *flag.FlagSet) *globals {
	return &globals{
		db:     fs.String("db", "", "path to this node's database (empty = memory only)"),
		wallet: fs.String("wallet", envOr("BCGO_WALLET", blockchain.DefaultWalletFile), "path to the wallet file"),
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}


func openChainDB(path string) (*blockchain.Blockchain, *bolt.DB, error) {
	db, err := bolt.Open(path, 0600, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("open %s: %w", path, err)
	}

	bc, err := blockchain.LoadFromDB(db)
	if err != nil {
		bc = blockchain.NewBlockchain()
		if err := bc.SaveToDB(db); err != nil {
			db.Close()
			return nil, nil, fmt.Errorf("write genesis to %s: %w", path, err)
		}
		fmt.Printf("created a new chain at %s (genesis %x)\n", path, bc.GenesisHash()[:4])
	}

	return bc, db, nil
}

func requireAddress(flagName, address string) error {
	if address == "" {
		return fmt.Errorf("-%s is required", flagName)
	}
	if !blockchain.ValidateAddress(address) {
		return fmt.Errorf("-%s: %q is not a valid address (checksum failed)", flagName, address)
	}
	return nil
}
