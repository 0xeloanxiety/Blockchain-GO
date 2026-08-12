#!/usr/bin/env bash
# network.sh N — boot N dual-role nodes on localhost, fully meshed.
#
# Each node gets its own database under data/, so once you stop the network you
# can still open any node and compare what it saw:
#
#   ./blockchainBin status -db data/n1.db
#   ./blockchainBin printchain -db data/n2.db
#
# Re-running resumes from those databases. Set RESET=1 to wipe them first.
set -euo pipefail

N=${1:-3}
BASE_PORT=${BASE_PORT:-3001}
DATA=${DATA:-data}
RESET=${RESET:-0}

cd "$(dirname "$0")/.."
go build -o blockchainBin ./cmd/blockchain-go

mkdir -p "$DATA"
if [ "$RESET" = "1" ]; then
    echo "RESET=1, wiping $DATA/n*.db"
    rm -f "$DATA"/n*.db
fi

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
    echo "starting $name on port $((BASE_PORT + i)) db=$DATA/n$i.db peers=[$peers]"
    ./blockchainBin listen \
        -port "$((BASE_PORT + i))" \
        -name "$name" \
        -db "$DATA/n$i.db" \
        -peers "$peers" &
    pids+=($!)
done

echo
echo "Ctrl-C to stop. The databases in $DATA/ survive; inspect them with:"
echo "  ./blockchainBin status -db $DATA/n0.db"
echo

wait
