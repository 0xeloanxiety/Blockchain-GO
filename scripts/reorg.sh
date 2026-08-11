#!/usr/bin/env bash
# reorg.sh — one honest node, one attacker. Watch a longer rival branch replace
# history, and watch the payment it displaced come back out of the mempool.
set -euo pipefail

cd "$(dirname "$0")/.."
go build -o blockchainBin ./cmd/blockchain-go

WORK=$(mktemp -d)
LOG="$WORK/n0.log"
cleanup() { kill "${pid:-}" 2>/dev/null || true; rm -rf "$WORK"; }
trap cleanup EXIT INT TERM

echo "== booting honest node N0 on :3001 (db $WORK/n0.db) =="
./blockchainBin listen -port 3001 -name N0 -db "$WORK/n0.db" >"$LOG" 2>&1 &
pid=$!
sleep 1

echo "== attacker dials in: pays, waits for N0 to mine, then pushes a longer branch =="
./blockchainBin dial -peer localhost:3001 -name ATK -attack | sed 's/^/  ATK | /'

sleep 6
kill "$pid" 2>/dev/null || true
wait "$pid" 2>/dev/null || true

echo
echo "== what N0 saw =="
grep -E 'accepted|MINED|REORG|mempool after reorg|chain:' "$LOG" | sed 's/^/  N0  | /'