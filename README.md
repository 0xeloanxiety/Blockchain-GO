# Blockchain-GO

A blockchain implemented from scratch in Go: proof-of-work, UTXO transactions,
ECDSA-signed spends, base58 addresses, a mempool, and enough peer-to-peer gossip
for nodes to sync, fork, and reorganise.

It is built to be poked at. Every piece has a command attached to it, so you can
create a wallet, mine yourself some coins, spend them, and then open the database
afterwards to see exactly what that did to the chain.

## Quick start

```sh
./scripts/seed.sh
```

That builds the binary and leaves you a chain in `data/play.db` with two funded
wallets. It prints the two addresses and the commands to try next.

To save typing the paths on every command:

```sh
export BCGO_DB=data/play.db
export BCGO_WALLET=data/play.dat
```

## A walkthrough

Starting from nothing, without the seed script:

```sh
go build -o blockchainBin ./cmd/blockchain-go
export BCGO_DB=data/mine.db BCGO_WALLET=data/mine.dat

./blockchainBin createWallet          # -> alice
./blockchainBin createWallet          # -> bob
```

A new wallet is empty, and nothing in the genesis block belongs to you. The
genesis reward is locked to an address whose private key nobody has, which is
deliberate: it means the only way to get coins is to mine them.

```sh
./blockchainBin mine -to <alice>
./blockchainBin getBalance -address <alice>
# Balance of '1...': 100
```

Now spend some:

```sh
./blockchainBin sendT -from <alice> -to <bob> -amount 30
./blockchainBin getBalance -address <bob>     # 30
./blockchainBin getBalance -address <alice>   # 70
```

The interesting part is where alice's 70 lives:

```sh
./blockchainBin utxos -address <alice>
```

```
  TRANSACTION                                                       INDEX  VALUE
  89d5f3fd42b9b89b92672ede189e2a55da2aa63a30a2f433a67f75c9f7ea603d  1      70
```

She does not have "70 coins" in an account. She has one *output* worth 70, which
is the change handed back when her 100 was spent. Paying bob 30 did not subtract
30 from a number; it destroyed an output of 100 and created two new ones, 30 for
bob and 70 back to alice. Follow it in the transaction itself:

```sh
./blockchainBin printtx -id 89d5f3fd     # a unique prefix is enough
```

Mine to alice a second time and `utxos` shows two separate outputs. That is why a
wallet holding the same balance can behave differently when it spends.

## Commands

Every command takes `-db PATH` and `-wallet PATH`, defaulting to `blockchain.db`
and `wallet.dat`, or to `$BCGO_DB` and `$BCGO_WALLET` when those are set.

| Command | What it does |
| --- | --- |
| `createWallet` | generate a key pair, print its address |
| `listAddresses` | every address in the wallet file |
| `mine -to ADDR` | mine a block paying the reward to ADDR |
| `sendT -from A -to B -amount N` | build, sign and mine a transaction |
| `sendT ... -peer HOST:PORT` | build and sign it, then hand it to a running node |
| `getBalance -address ADDR` | total spendable |
| `utxos -address ADDR` | each unspent output separately |
| `printchain` | every block and the transactions in it |
| `printtx -id TXID` | one transaction's inputs and outputs |
| `status` | height, tip, genesis, validity |
| `listen -port N` | run a node |
| `dial -peer HOST:PORT` | run the scripted demo client |

Run `./blockchainBin COMMAND -h` for a command's own flags.

## Running a network

```sh
./scripts/network.sh 3
```

Three nodes on ports 3001-3003, fully meshed, each with its own database under
`data/`. They pull from each other every few seconds, and mine whenever there are
transactions waiting. An idle network sits at height 1 and never grows: with
nothing to put in a block, no node has a reason to make one.

While it runs, send a real transaction into it from a fourth chain:

```sh
./blockchainBin mine -to <alice> -db data/sender.db -wallet data/play.dat
./blockchainBin sendT -from <alice> -to <bob> -amount 25 \
    -db data/sender.db -wallet data/play.dat -peer localhost:3001
```

The node pulls your blocks first (it has to, or it could not verify the
transaction's inputs), accepts the transaction into its mempool, and mines it a
few seconds later. Its peers then sync it.

Stop the network with Ctrl-C and the databases are still there:

```sh
./blockchainBin status -db data/n1.db
./blockchainBin printchain -db data/n2.db
```

Comparing two nodes' databases after a fork is the point. A reorg is much easier
to believe once you have looked at both sides of it.

## The demos

```sh
./scripts/doublespend.sh   # two conflicting spends, one replay, one survivor
./scripts/reorg.sh         # a longer rival branch rewrites history
```

Both leave their node's database behind under `data/`, so you can walk the chain
yourself once the script has had its say.

## Project layout

```
Blockchain-GO/
├── go.mod                     # module: github.com/0xeloanxiety/blockchain-go
├── blockchain/                # the core: blocks, PoW, transactions, wallets, mempool, storage
├── cmd/blockchain-go/
│   ├── main.go                # entrypoint, error reporting
│   ├── cli.go                 # command table, shared flags, chain opening
│   ├── cmd_chain.go           # commands that read or extend a chain
│   ├── cmd_wallet.go          # wallet file commands
│   ├── cmd_node.go            # listen and dial, flag parsing only
│   ├── net.go                 # the wire protocol
│   └── node.go                # a running node's state
└── scripts/                   # seed and multi-node demos
```

`cmd/` holds thin entrypoints; the real logic lives in `blockchain/`, which keeps
it testable and reusable and matches how most Go projects are laid out.

## Notes

**One genesis.** Every chain here starts from the same genesis block, fixed in
`blockchain/genesis.go` with a hardcoded address and timestamp. A database built
by the CLI can therefore be served by `listen` and synced by peers. `status` tells
you if a chain has drifted off it, and nodes refuse to talk to peers that have.

**Databases are exclusive.** bolt takes a lock on the file, so two nodes cannot
share one. `listen` and `dial` require `-db` explicitly and ignore `$BCGO_DB` for
that reason.

**Proof-of-work is deliberately easy** (`targetBits = 16`), so mining is instant
and you can build a chain to experiment with in seconds.


## GOB Encoding/Decoding Explained in `wallet.go` and `wallets.go`

In the file `wallet.go`, two types of Wallet Structure are declared:
- Wallet {PrivateKey ecdsa.PrivateKey, PublicKey []byte}
- gobWallet {D []byte, PublicKey []byte}

### What is the use of gobWallet struct and why is it declared ?

We are using the P-256 elliptic curve in this project which is also known as`secp256r1` elliptic curve.

**The Problem**

In order to answer the above question, we need to understand why only a `Wallet` struct is not enough and does the work.
`PrivateKey ecdsa.PrivateKey` in the `Wallet` struct consists of two more field internally which are:
- `PublicKey ecdsa.PublicKey`
- `D *big.Int`

Here as we can see `PublicKey` also again consists of some more fields:
- `elliptic.Curve`
- `X,Y *big.Int`

`elliptic.Curve` is an interface, so it means that the `PublicKey` consist of a curve,X,Y where curve must be an interface of type `Curve`.
- In order to Encode the Wallet, we also need to take care that these internal fields have their own custom build `GobEncoder/GobDecoder` function implemented (for eg big.Int do implement the GobEncoder/GobDecoder).
- In case of `interface` type like in this case `elliptic.Curve`, one needs to register every concrete type which can possibly occur while encoding using `gob.Register(ConcreteType{})`, here we are using only one type of concrete type which satisfies the `elliptic.Curve's` interface (i.e. `elliptic.P256()`).
- So we need register the `elliptic.P256()'s type` in order to encode the Wallet.
- But the type returned by elliptic.P256() is actually an `unexported` type

- While encoding a struct which has all the types `unexported`, gob will not be able to encode that struct and hit with a hard error, whereas if a struct has mixed types `exported` and `unexported`, it silently ignores(encode them as empty struct) the unexported types and encode the exported types which is worth taking care of as it might lead to incorrect encoding.

So how to encode the Wallet type then?
We need to store the Wallet information inside the `wallet.dat` file and the data needs to be encoded in `[]byte`

**Fix Used**

The reason we made another struct `gobWallet` is because of the above problem we were facing while encoding the `Wallet` struct.

If we see `gobWallet` struct :

```go
type gobWallet struct{
	D []byte
	PublicKey []byte
}
```

It consists of two concrete types :
- `D []byte`
- `PublicKey []byte`

Both of the types in the struct are byte slice, which means we don't have to think about registering any type.

We need to implement custom GobEncoding/GobDecoding methods which will get triggered when gob will be encoding `Wallets` (it's different from `Wallet`).
In `wallets.go`, `Wallets` struct defines a `map` which is string->*Wallet type, which stores `address->*Wallet`, so whenever a new address is created, the wallet corressponding to it need to be stored in the `wallet.dat` file or the `file` field of the `Wallets` struct.

In order to store it in the file, every `Wallet` need to be encoded, and that custom encoding of `Wallet` is what `GobEncode/GobDecode` implements, and these functions are triggered internally when `Encode` and `Decode` are called in `Save()` and `load()` functions.

***How is Wallet Encoded ?***

Here is the custom GobEncode used in `wallet.go`

```go 
func (w Wallet) GobEncode() ([]byte,error){
	var buf bytes.Buffer
	enc:= gob.NewEncoder(&buf)
	err:= enc.Encode(gobWallet{
		D: w.PrivateKey.D.Bytes(),
		PublicKey: w.PublicKey,
	})
	return buf.Bytes(),err
}
```
As it can be seen, we are only encoding the `D` value which is the private key and the `PublicKey`, and wrapping them around the `gobWallet` structure to encode.

Then what about the other parts of `Wallet`??

Let's look at the `GobDecoder` for that:

```go 
func (w *Wallet) GobDecode(data []byte) error{
	var gw gobWallet
	dec:= gob.NewDecoder(bytes.NewReader(data))
	if err:= dec.Decode(&gw);err!=nil{
		return err
	}

	curve:= elliptic.P256()
	d:= new(big.Int).SetBytes(gw.D)
	x,y:= curve.ScalarBaseMult(gw.D)

	w.PrivateKey= ecdsa.PrivateKey{
		PublicKey: ecdsa.PublicKey{Curve: curve, X: x, Y: y},
		D: d,
	}
	w.PublicKey= gw.PublicKey
	return nil
}
```

After decoding the value in the `gw` variable, we are building the `Wallet` again.
- Our curve is always `elliptic.P256()`
- `D` is derived by convert from []byte to big.Int
- `X & Y` combines to makes the Public key, and they are derived my multiplying `D`(private key) with the generator point `G`(this is a fixed elliptic curve point).

Hence, we are re-forming the `Wallet` after decoding the data into `gobWallet`.

***Summarizing the Flow***

1. When `load()` function is called, it first opens the `.dat` file and Decodes the content of the file, and Decode the content or data of the file in the format of `Wallets`, which will Decode it into individual `Wallet` internally and this internal Decoding is using `GobEncode` function in `wallet.go`, which actually decodes it into `gobWallet` struct and then `Wallet` struct is built using the fields of `gobWallet` and this happens for all the Wallets. One important thing here is that `Wallets` also contain the field `file` and this won't be decoded as this is an `unexported` field (small first letter), hence gob is ignoring it at the time of   `Encoding` which is not a bug but is the intended behaviour.

2. When `Save()` function is called, it takes the `Wallets` structure and encodes it into `[]bytes` format inside a bytes Buffer, and to do so it needs to encode every individual `Wallet` in the map, to encode the inidividual `Wallet`, the encoder will use the `GobEncode` function in the `wallet.go` file and will only encode the `D` and `PublicKey` (by building the `gobWallet`), as the other information can be derived from this each time when `Decoding` back. Again the same thing as mentioned above that due to the `unexported` field `file` in `Wallets`, gob will ignore it and won't encode it. 


**-------------------------------------------------------------------------------------------------**