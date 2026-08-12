package blockchain

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"os"
	"sort"
)

// when no path is given, it acts as a fallback file
const DefaultWalletFile = "wallet.dat"

type Wallets struct {
	Wallets map[string]*Wallet
	file    string // unexported field, hence gob ignores it
}

// NewWallets loads the wallet set stored at file. A missing file is not an error: it yields an empty set that Save will create.
func NewWallets(file string) (*Wallets, error) {
	if file == "" {
		file = DefaultWalletFile
	}
	ws := &Wallets{Wallets: make(map[string]*Wallet), file: file}
	if err := ws.load(); err != nil {
		return nil, err
	}
	return ws, nil
}

func (ws *Wallets) File() string { return ws.file }

func (ws *Wallets) CreateWallet() string {
	wallet := NewWallet()
	address := string(wallet.GetAddress())

	ws.Wallets[address] = wallet
	return address
}

func (ws *Wallets) GetWallet(address string) (*Wallet, error) {
	wallet, ok := ws.Wallets[address]
	if !ok {
		return nil, fmt.Errorf("no wallet for address %s in %s", address, ws.file)
	}
	return wallet, nil
}

// GetAddresses returns every address in the set, sorted so that repeated runs
// list them in the same order.
func (ws *Wallets) GetAddresses() []string {
	addresses := make([]string, 0, len(ws.Wallets))
	for address := range ws.Wallets {
		addresses = append(addresses, address)
	}
	sort.Strings(addresses)
	return addresses
}

func (ws *Wallets) load() error {
	if _, err := os.Stat(ws.file); os.IsNotExist(err) {
		return nil
	}

	fileContent, err := os.ReadFile(ws.file)
	if err != nil {
		return fmt.Errorf("read %s: %w", ws.file, err)
	}

	var decoded Wallets
	if err := gob.NewDecoder(bytes.NewReader(fileContent)).Decode(&decoded); err != nil {
		return fmt.Errorf("decode %s: %w", ws.file, err)
	}

	// first time it will load nothing and decoded.Wallets will be nil
	if decoded.Wallets != nil {
		ws.Wallets = decoded.Wallets
	}
	return nil
}

// Save writes the set back to the file it was loaded from. The file holds private keys, so it is written owner-only.
func (ws *Wallets) Save() error {
	var content bytes.Buffer
	if err := gob.NewEncoder(&content).Encode(ws); err != nil {
		return fmt.Errorf("encode wallets: %w", err)
	}
	if err := os.WriteFile(ws.file, content.Bytes(), 0600); err != nil {
		return fmt.Errorf("write %s: %w", ws.file, err)
	}
	return nil
}
