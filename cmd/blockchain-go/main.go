// Command blockchain-go is the CLI entrypoint for the blockchain built in this
// project. Command routing lives in cli.go; this only reports failures.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

func main() {
	if err := Run(os.Args[1:]); err != nil {
		// ErrHelp means usage has already been printed.
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
		}
		os.Exit(1)
	}
}
