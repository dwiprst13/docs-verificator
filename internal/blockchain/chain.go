package blockchain

import "fmt"

type Blockchain struct {
	Chain []*Block
}

func InitBlockchain() *Blockchain {
	return &Blockchain{
		Chain: []*Block{GenesisBlock()},
	}
}

func (bc *Blockchain) AddBlock(data string) {
	prevBlock := bc.Chain[len(bc.Chain)-1]
	newBlock := CreateBlock(prevBlock, data)
	bc.Chain = append(bc.Chain, newBlock)
}

func (bc *Blockchain) IsChainValid() bool {
	for i := 1; i < len(bc.Chain); i++ {
		currentBlock := bc.Chain[i]
		prevBlock := bc.Chain[i-1]

		if currentBlock.Hash != currentBlock.CalculateHash() {
			fmt.Printf("Block %d has invalid hash\n", currentBlock.Index)
			return false
		}

		if currentBlock.PrevHash != prevBlock.Hash {
			fmt.Printf("Block %d has invalid prevHash\n", currentBlock.Index)
			return false
		}
	}
	return true
}
