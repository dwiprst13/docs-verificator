package record

import (
	"encoding/json"
	"errors"

	"mr-validator/internal/blockchain"
)

type LedgerEntry struct {
	RecordID  string `json:"record_id"`
	Hash      string `json:"hash"`
	Signature string `json:"signature"`
}

type Repository struct {
	chain *blockchain.Blockchain
}

func NewRepository(chain *blockchain.Blockchain) *Repository {
	return &Repository{chain: chain}
}

func (r *Repository) Save(entry LedgerEntry) (*blockchain.Block, error) {
	payload, err := json.Marshal(entry)
	if err != nil {
		return nil, err
	}

	prev := r.chain.Chain[len(r.chain.Chain)-1]
	newBlock := blockchain.CreateBlock(prev, string(payload))
	r.chain.Chain = append(r.chain.Chain, newBlock)
	return newBlock, nil
}

func (r *Repository) FindByRecordID(recordID string) (*LedgerEntry, error) {
	for _, block := range r.chain.Chain {
		var entry LedgerEntry
		if err := json.Unmarshal([]byte(block.Data), &entry); err != nil {
			continue 
		}
		if entry.RecordID == recordID {
			return &entry, nil
		}
	}
	return nil, errors.New("record not found in ledger")
}

func (r *Repository) Chain() *blockchain.Blockchain {
	return r.chain
}
