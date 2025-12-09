package v1

import (
	"encoding/json"
	"net/http"
	"strings"

	"mr-validator/internal/record"
	"mr-validator/internal/utils"
)

type verifyRequest struct {
	ID             string `json:"id"`
	PatientName    string `json:"patient_name"`
	VisitDate      string `json:"visit_date"`
	Diagnosis      string `json:"diagnosis"`
	Doctor         string `json:"doctor"`
	DocumentNumber string `json:"document_number"`
}

// VerifyRecord handles POST /api/v1/verify
func (h *Handler) VerifyRecord(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req verifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	rec := record.MedicalRecord{
		ID:             strings.TrimSpace(req.ID),
		PatientName:    strings.TrimSpace(req.PatientName),
		VisitDate:      strings.TrimSpace(req.VisitDate),
		Diagnosis:      strings.TrimSpace(req.Diagnosis),
		Doctor:         strings.TrimSpace(req.Doctor),
		DocumentNumber: strings.TrimSpace(req.DocumentNumber),
	}

	if err := validateRecordPayload(rec); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.VerifyService.Verify(rec); err != nil {
		utils.Info("record_verification_failed", map[string]interface{}{
			"record_id": rec.ID,
			"reason":    err.Error(),
		})
		utils.WriteError(w, http.StatusUnauthorized, err.Error())
		return
	}

	utils.Info("record_verified", map[string]interface{}{
		"record_id": rec.ID,
	})

	utils.WriteJSON(w, http.StatusOK, utils.APIResponse{
		Success: true,
		Message: "record is valid",
	})
}
