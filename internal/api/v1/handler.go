package v1

import (
	"crypto/rsa"
	"fmt"
	"mr-validator/internal/record"
	"mr-validator/internal/verification"
)

type Handler struct {
	RecordService  *record.Service
	VerifyService  *verification.Service
	PrivateKey     *rsa.PrivateKey
	Repo           *record.Repository
	BlockchainPath string
}

func NewHandler(recordSvc *record.Service, verifySvc *verification.Service, priv *rsa.PrivateKey, repo *record.Repository, bcPath string) *Handler {
	return &Handler{
		RecordService:  recordSvc,
		VerifyService:  verifySvc,
		PrivateKey:     priv,
		Repo:           repo,
		BlockchainPath: bcPath,
	}
}

func validateRecordPayload(rec record.MedicalRecord) error {
	if rec.ID == "" {
		return fmt.Errorf("id is required")
	}
	if rec.PatientName == "" {
		return fmt.Errorf("patient_name is required")
	}
	if rec.VisitDate == "" {
		return fmt.Errorf("visit_date is required")
	}
	if rec.Diagnosis == "" {
		return fmt.Errorf("diagnosis is required")
	}
	if rec.Doctor == "" {
		return fmt.Errorf("doctor is required")
	}
	if rec.DocumentNumber == "" {
		return fmt.Errorf("document_number is required")
	}
	return nil
}
