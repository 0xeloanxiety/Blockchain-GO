package main

import (
	"flag"
	"strings"
)

func cmdListen(args []string) error {
	fs := flag.NewFlagSet("listen", flag.ExitOnError)
	port := fs.String("port", "3001", "port to listen on")
	name := fs.String("name", "B", "node name for log lines")
	peers := fs.String("peers", "", "comma-separated peer addresses to sync with")
	deaf := fs.Bool("deaf", false, "skip genesis check (rogue listener)")
	g := registerNode(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}

	var peerList []string
	if *peers != "" {
		peerList = strings.Split(*peers, ",")
	}

	return runListen(*port, *name, *g.db, *g.wallet, peerList, *deaf)
}

func cmdDial(args []string) error {
	fs := flag.NewFlagSet("dial", flag.ExitOnError)
	peer := fs.String("peer", "localhost:3001", "address of the peer to dial")
	name := fs.String("name", "A", "node name for log lines")
	rogue := fs.Bool("rogue", false, "run on a rogue/forked genesis")
	attack := fs.Bool("attack", false, "after paying, push a longer rival branch")
	g := registerNode(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}

	return runDial(*peer, *name, *g.wallet, *rogue, *attack)
}
