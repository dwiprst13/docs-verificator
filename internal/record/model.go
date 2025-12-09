package record

import "fmt"

type MedicalRecord struct {
	ID             string
	PatientName    string
	VisitDate      string
	Diagnosis      string
	Doctor         string
	DocumentNumber string
}

func (m MedicalRecord) CanonicalString() string {
	return fmt.Sprintf("%s|%s|%s|%s|%s|%s",
		m.ID,
		m.PatientName,
		m.VisitDate,
		m.Diagnosis,
		m.Doctor,
		m.DocumentNumber,
	)
}
