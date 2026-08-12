#!/usr/bin/env bash
# doublespend.sh — one honest node, one dialer that tries to spend the same
# output twice and then replay a transaction it already sent. Neither works.
#
# The node's database is left behind in data/doublespend/ so you can confirm
# for yourself that only one of the three transactions made it into a block.
set -euo pipefail

cd "$(dirname "$0")/.."
go build -o blockchainBin ./cmd/blockchain-go

WORK=data/doublespend
LOG="$WORK/n0.log"
mkdir -p "$WORK"
rm -f "$WORK"/*.db "$WORK"/*.dat "$LOG"

cleanup() { kill "${pid:-}" 2>/dev/null || true; }
trap cleanup EXIT INT TERM

echo "== booting honest node N0 on :3001 =="
./blockchainBin listen -port 3001 -name N0 -db "$WORK/n0.db" >"$LOG" 2>&1 &
pid=$!
sleep 1

echo "== dialer sends three transactions, only one of which can be valid =="
echo "   tx1: A -> B 10"
echo "   tx2: A -> C  7   (spends the same output as tx1)"
echo "   tx1: A -> B 10   (a replay of the first one)"
./blockchainBin dial -peer localhost:3001 -name ATK -wallet "$WORK/atk.dat" >/dev/null 2>&1

sleep 7
kill "$pid" 2>/dev/null || true
wait "$pid" 2>/dev/null || true

echo
echo "== what N0 did with them =="
grep -E 'accepted|REJECTED|MINED' "$LOG" | fold -s -w 100 | sed 's/^/  N0  | /'

echo
echo "One accepted, two refused, and the mined block holds a single transaction."
echo "  - tx2 was caught by the outpoint check: its input names an output that a"
echo "    transaction already in the mempool is spending. That is the double-spend."
echo "  - the second tx1 was caught by plain deduplication: already pending."
echo "Neither refusal needed the block to be mined. The mempool refuses conflicts"
echo "on arrival, which is why the miner never has to choose between them."
echo
echo "See it in the chain itself:"
echo "  ./blockchainBin printchain -db $WORK/n0.db"
