package blockchain

const GenesisAddress = "1FH7donhSmW3vNN76467YuL7a2byTCSj7t"
const genesisData = "The Times 03/Jan/2009 Chancellor on brink of second bailout for banks"
const genesisTimestamp int64 = 1231006505

func GenesisBlock() *Block{
	genesisTx:=NewCoinbaseTX(GenesisAddress,genesisData)
	block:= newBlockAt([]*Transaction{genesisTx},[]byte{},genesisTimestamp)
	return block
}

func NewBlockchain() *Blockchain{
	genesis:= GenesisBlock()
	return &Blockchain{[]*Block{genesis}}
}

func (bc *Blockchain) GenesisHash() []byte{
	return bc.blocks[0].Hash
}