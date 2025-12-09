package blockchain

import (
	"encoding/json"
	"errors"
	"os"
)

func SaveToFile(bc *Blockchain, path string) error {
	data, err := json.MarshalIndent(bc.Chain, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func LoadFromFile(path string) (*Blockchain, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return InitBlockchain(), nil
		}
		return nil, err
	}

	if len(content) == 0 {
		return InitBlockchain(), nil
	}

	var blocks []*Block
	if err := json.Unmarshal(content, &blocks); err != nil {
		return nil, err
	}

	bc := &Blockchain{Chain: blocks}
	if !bc.IsChainValid() {
		return nil, errors.New("loaded chain is invalid")
	}
	return bc, nil
}
