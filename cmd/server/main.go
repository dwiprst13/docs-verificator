package main

import (
	"crypto/rsa"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"mr-validator/internal/api"
	v1 "mr-validator/internal/api/v1"
	"mr-validator/internal/blockchain"
	"mr-validator/internal/record"
	"mr-validator/internal/signature"
	"mr-validator/internal/utils"
	"mr-validator/internal/verification"
)

func main() {
	addr := ":8080"
	bcPath := filepath.Join("storage", "blockchain.json")
	privPath := filepath.Join("storage", "keys", "private.pem")
	pubPath := filepath.Join("storage", "keys", "public.pem")

	chain, err := blockchain.LoadFromFile(bcPath)
	if err != nil {
		log.Fatalf("load blockchain: %v", err)
	}

	priv, pub, err := loadOrGenerateKeys(privPath, pubPath)
	if err != nil {
		log.Fatalf("init keys: %v", err)
	}

	repo := record.NewRepository(chain)
	recordSvc := record.NewService(repo)
	verifySvc := verification.NewService(repo, pub)

	handler := v1.NewHandler(recordSvc, verifySvc, priv, repo, bcPath)
	router := api.NewRouter(handler)

	utils.Info("server_start", map[string]interface{}{
		"addr": addr,
	})

	fmt.Printf("Server listening on %s\n", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}

func loadOrGenerateKeys(privPath, pubPath string) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privBytes, err := os.ReadFile(privPath)
	if err == nil && len(privBytes) > 0 {
		privKey, err := signature.BytesToPrivateKey(privBytes)
		if err == nil {
			return privKey, &privKey.PublicKey, nil
		}
	}

	priv, pub, err := signature.GenerateKeyPair()
	if err != nil {
		return nil, nil, err
	}

	if err := os.MkdirAll(filepath.Dir(privPath), 0o755); err != nil {
		return nil, nil, err
	}

	if err := os.WriteFile(privPath, signature.PrivateKeyToBytes(priv), 0o600); err != nil {
		return nil, nil, err
	}

	pubBytes, err := signature.PublicKeyToBytes(pub)
	if err != nil {
		return nil, nil, err
	}
	if err := os.WriteFile(pubPath, pubBytes, 0o644); err != nil {
		return nil, nil, err
	}

	return priv, pub, nil
}
