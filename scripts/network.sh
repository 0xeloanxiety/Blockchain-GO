#!/usr/bin/env bash
# network.sh N — boot N dual-role nodes on localhost, fully meshed.
set -euo pipefail

N=${1:-3}
BASE_PORT=${BASE_PORT:-3001}

cd "$(dirname "$0")/.."
go build -o blockchainBin ./cmd/blockchain-go

pids=()
cleanup() { kill "${pids[@]}" 2>/dev/null || true; }
trap cleanup EXIT INT TERM

for ((i = 0; i < N; i++)); do
    peers=""
    for ((j = 0; j < N; j++)); do
        [ "$i" -eq "$j" ] && continue
        peers="${peers:+$peers,}localhost:$((BASE_PORT + j))"
    done

    name="N$i"
    echo "starting $name on port $((BASE_PORT + i)) peers=[$peers]"
    ./blockchainBin listen -port "$((BASE_PORT + i))" -name "$name" -peers "$peers" &
    pids+=($!)
done

wait