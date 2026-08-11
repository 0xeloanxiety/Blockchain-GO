# Blockchain-GO

A blockchain implemented from scratch in Go, built while learning Go and working toward auditing Cosmos-SDK-based DLT projects.

## Project layout

```
Blockchain-GO/
├── go.mod                     # module: github.com/0xeloanxiety/blockchain-go
├── cmd/blockchain-go/         # CLI entrypoint — main, cli, net, node
├── blockchain/                # core package: Block, Blockchain, proof-of-work, transactions
└── scripts/                   # runnable multi-node demos
```

`cmd/` holds thin entrypoints; all real logic lives in importable packages (starting with `blockchain/`). This keeps the core logic testable and reusable, and matches how most real-world Go projects (including the Cosmos SDK) are laid out.

## Running

```sh
go run ./cmd/blockchain-go
```

## Status

Following the lessons in [`../lessons/`](../lessons/). See lesson 6 for the current milestone (CLI with `addblock`/`printchain`).
