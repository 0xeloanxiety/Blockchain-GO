#!/usr/bin/env bash
# seed.sh — build a small chain with two funded wallets, so there is something
# to poke at without having to mine your way up from nothing.
#
# Everything lands in data/, which is gitignored. Re-run it any time to start
# over.
set -euo pipefail

cd "$(dirname "$0")/.."
go build -o blockchainBin ./cmd/blockchain-go

DATA=data
DB=$DATA/play.db
WALLET=$DATA/play.dat

mkdir -p "$DATA"
rm -f "$DB" "$WALLET"

new_address() {
    ./blockchainBin createWallet -db "$DB" -wallet "$WALLET" |
        awk '/^Your new address:/ { print $4 }'
}

alice=$(new_address)
bob=$(new_address)

echo "== mining two blocks to alice =="
./blockchainBin mine -to "$alice" -db "$DB" -wallet "$WALLET" | sed 's/^/  /'
./blockchainBin mine -to "$alice" -db "$DB" -wallet "$WALLET" | sed 's/^/  /'

echo
echo "== alice pays bob 30 =="
./blockchainBin sendT -from "$alice" -to "$bob" -amount 30 -db "$DB" -wallet "$WALLET" | sed 's/^/  /'

echo
echo "================================================================"
echo "  alice  $alice"
echo "  bob    $bob"
echo
echo "  chain   $DB"
echo "  wallets $WALLET"
echo "================================================================"
echo
echo "Point your shell at it so you can stop repeating the paths:"
echo
echo "  export BCGO_DB=$DATA/play.db"
echo "  export BCGO_WALLET=$DATA/play.dat"
echo
echo "Then try:"
echo
echo "  ./blockchainBin status"
echo "  ./blockchainBin getBalance -address $alice"
echo "  ./blockchainBin utxos -address $alice        # where the balance actually lives"
echo "  ./blockchainBin printchain"
echo "  ./blockchainBin sendT -from $bob -to $alice -amount 5"
echo
echo "Notice that alice's 170 is not one pile: mining paid her two separate"
echo "outputs of 100, and paying bob spent one of them and handed back change."
