package blockchain

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/gagliardetto/solana-go"
	"github.com/joho/godotenv"
)

type Signer struct {
	privateKey solana.PrivateKey
	publicKey  solana.PublicKey
}

func NewSigner() (*Signer, error) {
	_ = godotenv.Load()

	key := os.Getenv("SOLANA_PRIVATE_KEY")
	if key == "" {
		return nil, fmt.Errorf("SOLANA_PRIVATE_KEY not found")
	}

	var bytes []byte

	if err := json.Unmarshal([]byte(key), &bytes); err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}

	privateKey := solana.PrivateKey(bytes)

	return &Signer{
		privateKey: privateKey,
		publicKey:  privateKey.PublicKey(),
	}, nil
}

func (s *Signer) PublicKey() solana.PublicKey {
	return s.publicKey
}

func (s *Signer) PrivateKey() solana.PrivateKey {
	return s.privateKey
}