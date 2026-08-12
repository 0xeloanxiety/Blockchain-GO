#!/usr/bin/env bash
# reorg.sh — one honest node, one attacker. Watch a longer rival branch replace
# history, and watch the payment it displaced come back out of the mempool.
#
# The node's database is left behind in data/reorg/ so you can look at the
# rewritten chain yourself once the demo is over.
set -euo pipefail

cd "$(dirname "$0")/.."
go build -o blockchainBin ./cmd/blockchain-go

WORK=data/reorg
LOG="$WORK/n0.log"
mkdir -p "$WORK"
rm -f "$WORK"/*.db "$WORK"/*.dat "$LOG"

cleanup() { kill "${pid:-}" 2>/dev/null || true; }
trap cleanup EXIT INT TERM

echo "== booting honest node N0 on :3001 (db $WORK/n0.db) =="
./blockchainBin listen -port 3001 -name N0 -db "$WORK/n0.db" >"$LOG" 2>&1 &
pid=$!
sleep 1

echo "== attacker dials in: pays, waits for N0 to mine, then pushes a longer branch =="
./blockchainBin dial -peer localhost:3001 -name ATK -wallet "$WORK/atk.dat" -attack | sed 's/^/  ATK | /'

sleep 6
kill "$pid" 2>/dev/null || true
wait "$pid" 2>/dev/null || true

echo
echo "== what N0 saw =="
grep -E 'accepted|MINED|REORG|mempool after reorg|chain:' "$LOG" | sed 's/^/  N0  | /'

echo
echo "== N0's chain, after the dust settled =="
./blockchainBin status -db "$WORK/n0.db" | sed 's/^/  /'
echo
echo "The database is still there. Walk the rewritten history with:"
echo "  ./blockchainBin printchain -db $WORK/n0.db"
