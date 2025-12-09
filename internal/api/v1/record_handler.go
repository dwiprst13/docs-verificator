package v1

import (
	"encoding/json"
	"net/http"
	"strings"

	"mr-validator/internal/blockchain"
	"mr-validator/internal/record"
	"mr-validator/internal/utils"
)

type createRecordRequest struct {
	ID             string `json:"id"`
	PatientName    string `json:"patient_name"`
	VisitDate      string `json:"visit_date"`
	Diagnosis      string `json:"diagnosis"`
	Doctor         string `json:"doctor"`
	DocumentNumber string `json:"document_number"`
}

// CreateRecord handles POST /api/v1/records
func (h *Handler) CreateRecord(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req createRecordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	recordModel := record.MedicalRecord{
		ID:             strings.TrimSpace(req.ID),
		PatientName:    strings.TrimSpace(req.PatientName),
		VisitDate:      strings.TrimSpace(req.VisitDate),
		Diagnosis:      strings.TrimSpace(req.Diagnosis),
		Doctor:         strings.TrimSpace(req.Doctor),
		DocumentNumber: strings.TrimSpace(req.DocumentNumber),
	}

	if err := validateRecordPayload(recordModel); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	entry, err := h.RecordService.CreateAndStore(recordModel, h.PrivateKey)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := blockchain.SaveToFile(h.Repo.Chain(), h.BlockchainPath); err != nil {
		utils.Error("persist_blockchain", err, map[string]interface{}{
			"record_id": recordModel.ID,
		})
		utils.WriteError(w, http.StatusInternalServerError, "failed to persist blockchain")
		return
	}

	utils.Info("record_created", map[string]interface{}{
		"record_id": recordModel.ID,
		"block":     len(h.Repo.Chain().Chain) - 1,
		"hash":      entry.Hash,
	})

	utils.WriteJSON(w, http.StatusCreated, utils.APIResponse{
		Success: true,
		Message: "record stored",
		Data: map[string]interface{}{
			"record_id": recordModel.ID,
			"hash":      entry.Hash,
			"signature": entry.Signature,
			"block":     len(h.Repo.Chain().Chain) - 1,
		},
	})
}
