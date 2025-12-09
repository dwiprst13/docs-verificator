package blockchain

import (
	"fmt"
	"time"

	"mr-validator/internal/utils"
)

type Block struct {
	Index     int
	Timestamp string
	Data      string 
	PrevHash  string
	Hash      string
}

func (b *Block) CalculateHash() string {
	record := fmt.Sprintf("%d%s%s%s", b.Index, b.Timestamp, b.Data, b.PrevHash)
	return utils.CalculateSHA256(record)
}

func CreateBlock(prevBlock *Block, data string) *Block {
	newBlock := &Block{
		Index:     prevBlock.Index + 1,
		Timestamp: time.Now().String(),
		Data:      data,
		PrevHash:  prevBlock.Hash,
	}
	newBlock.Hash = newBlock.CalculateHash()
	return newBlock
}

func GenesisBlock() *Block {
	genesis := &Block{
		Index:     0,
		Timestamp: time.Now().String(),
		Data:      "Genesis Block",
		PrevHash:  "",
	}
	genesis.Hash = genesis.CalculateHash()
	return genesis
}
