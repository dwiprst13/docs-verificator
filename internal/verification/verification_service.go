package verification

import (
	"crypto/rsa"
	"errors"
	"fmt"

	"mr-validator/internal/record"
	"mr-validator/internal/signature"
	"mr-validator/internal/utils"
)

type Service struct {
	repo   *record.Repository
	pubKey *rsa.PublicKey
}

func NewService(repo *record.Repository, pub *rsa.PublicKey) *Service {
	return &Service{repo: repo, pubKey: pub}
}

func (s *Service) Verify(rec record.MedicalRecord) error {
	entry, err := s.repo.FindByRecordID(rec.ID)
	if err != nil {
		return err
	}

	expectedHash := utils.CalculateSHA256(rec.CanonicalString())
	if entry.Hash != expectedHash {
		return errors.New("hash mismatch: data may be tampered")
	}

	if err := signature.VerifySignature(s.pubKey, entry.Hash, entry.Signature); err != nil {
		return fmt.Errorf("invalid signature: %w", err)
	}

	return nil
}
