package record

import (
	"crypto/rsa"
	"fmt"

	"mr-validator/internal/signature"
	"mr-validator/internal/utils"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateAndStore(record MedicalRecord, priv *rsa.PrivateKey) (LedgerEntry, error) {
	hash := utils.CalculateSHA256(record.CanonicalString())

	sig, err := signature.SignData(priv, hash)
	if err != nil {
		return LedgerEntry{}, fmt.Errorf("sign hash: %w", err)
	}

	entry := LedgerEntry{
		RecordID:  record.ID,
		Hash:      hash,
		Signature: sig,
	}

	if _, err := s.repo.Save(entry); err != nil {
		return LedgerEntry{}, fmt.Errorf("store to chain: %w", err)
	}

	return entry, nil
}
