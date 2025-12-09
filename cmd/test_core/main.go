package main

import (
	"fmt"
	"mr-validator/internal/blockchain"
	"mr-validator/internal/record"
	"mr-validator/internal/signature"
	"mr-validator/internal/verification"
	"os"
	"path/filepath"
)

func main() {
	fmt.Println("=== Starting Core Logic Verification ===")

	fmt.Println("\n[1] Generating Key Pair...")
	priv, pub, err := signature.GenerateKeyPair()
	if err != nil {
		panic(err)
	}
	fmt.Println("Keys generated successfully.")

	fmt.Println("\n[2] Loading Blockchain (or creating genesis)...")
	bcPath := filepath.Join("storage", "blockchain.json")
	chain, err := blockchain.LoadFromFile(bcPath)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Blockchain ready. Latest Block Hash: %s\n", chain.Chain[len(chain.Chain)-1].Hash)

	repo := record.NewRepository(chain)
	recService := record.NewService(repo)

	rec := record.MedicalRecord{
		ID:             "DOC-001",
		PatientName:    "Patient A",
		VisitDate:      "2024-06-01",
		Diagnosis:      "Flu",
		Doctor:         "Dr. John",
		DocumentNumber: "RM-0001",
	}
	fmt.Printf("\n[3] Hashing + signing record ID %s...\n", rec.ID)
	entry, err := recService.CreateAndStore(rec, priv)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Stored on chain: hash=%s...\n", entry.Hash[:16])

	if err := os.MkdirAll(filepath.Dir(bcPath), 0o755); err != nil {
		panic(err)
	}
	if err := blockchain.SaveToFile(repo.Chain(), bcPath); err != nil {
		panic(err)
	}
	fmt.Println("Blockchain persisted to storage/blockchain.json")

	fmt.Println("\n[5] Verifying record against ledger...")
	verifier := verification.NewService(repo, pub)
	if err := verifier.Verify(rec); err != nil {
		fmt.Printf("Verification FAILED: %v\n", err)
	} else {
		fmt.Println("Verification SUCCESS.")
	}

	fmt.Println("\n[6] Verifying Blockchain Integrity...")
	if chain.IsChainValid() {
		fmt.Println("Blockchain is VALID.")
	} else {
		fmt.Println("Blockchain is INVALID.")
	}

	fmt.Println("\n[7] Tampering with Record Data...")
	rec.Diagnosis = "Severe Flu"
	fmt.Println("Tampered diagnosis:", rec.Diagnosis)

	fmt.Println("Verifying tampered record...")
	if err := verifier.Verify(rec); err != nil {
		fmt.Printf("Tampered record rejected as expected: %v\n", err)
	} else {
		fmt.Println("Unexpected: tampered record passed verification.")
	}

	fmt.Println("\n=== Verification Complete ===")
}
