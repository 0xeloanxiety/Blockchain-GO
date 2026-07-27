package blockchain

import (
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
)

var (
	ErrInvalidTx= errors.New("Mempool: Invalid Transaction")
	ErrKnownTx= errors.New("Mempool: Transaction Already Pending")
	ErrConflict=errors.New("Mempool: Conflicts With A Pending Transaction")
)

type Mempool struct{
	mu  sync.Mutex
	txs map[string]*Transaction		//key:hex-encoding of txId
}

func NewMempool() *Mempool{
	return &Mempool{txs:make(map[string]*Transaction)}
}

// Add validates tx against the chain and against what is already pending.
// The caller must hold the node's chain lock.
func (mp *Mempool) Add(tx *Transaction, bc *Blockchain) error {
	if tx.IsCoinbase(){
		return ErrInvalidTx
	}

	err:= bc.VerifyTransaction(tx)
	if err!=nil{
		return ErrInvalidTx
	}

	
	encodedTxId:= hex.EncodeToString(tx.ID)
	if mp.txs[encodedTxId]!=nil{
		return ErrKnownTx
	}
	
	spent:= bc.spentOutpoints()

	mp.mu.Lock()
	defer mp.mu.Unlock()
	
	for _,vin:= range tx.Vin{
		key:= outpointKey(vin.Txid,vin.Vout)
		if spent[key]{
			return ErrConflict
		}
		for _, pending:= range mp.txs{
			for _,pin:= range pending.Vin{
				if outpointKey(pin.Txid,pin.Vout)==key{
					return fmt.Errorf("%w: output %s claimed by pending tx %x",ErrConflict,key,pending.ID[:4])
				}
			}
		}
	}

	mp.txs[encodedTxId]=tx
	return nil
}

func (mp *Mempool) Take(n int) []*Transaction{
	mp.mu.Lock()
	defer mp.mu.Unlock()

	out :=make([]*Transaction,0,n)
	for _,tx:= range mp.txs{
		if len(out)==n{
			break
		}
		out=append(out,tx)
	}
	return out
}

func (mp *Mempool) Remove(txs []*Transaction) {
	mp.mu.Lock()
	defer mp.mu.Unlock()

    for _, tx := range txs {
        delete(mp.txs, hex.EncodeToString(tx.ID))
    }
}

func (mp *Mempool) Size()int{
	mp.mu.Lock()
	defer mp.mu.Unlock()
	
	return len(mp.txs)
}