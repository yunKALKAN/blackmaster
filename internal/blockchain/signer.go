package blockchain

import (
	"fmt"
	"os"
	"strings"

	"github.com/gagliardetto/solana-go"
)

type Signer struct {
	privateKey solana.PrivateKey
	publicKey  solana.PublicKey
	source     string
}

func NewSigner() (*Signer, error) {
	// 1. Production/dev secret source:
	// SOLANA_PRIVATE_KEY must contain the Base58 private key.
	if encoded := strings.TrimSpace(os.Getenv("SOLANA_PRIVATE_KEY")); encoded != "" {
		privateKey, err := solana.PrivateKeyFromBase58(encoded)
		if err != nil {
			return nil, fmt.Errorf("SOLANA_PRIVATE_KEY okunamadı: %w", err)
		}

		return newValidatedSigner(privateKey, "env:SOLANA_PRIVATE_KEY")
	}

	// 2. Explicit keypair file.
	if path := strings.TrimSpace(os.Getenv("SOLANA_KEYPAIR")); path != "" {
		privateKey, err := solana.PrivateKeyFromSolanaKeygenFile(path)
		if err != nil {
			return nil, fmt.Errorf("SOLANA_KEYPAIR yüklenemedi: %w", err)
		}

		return newValidatedSigner(privateKey, "file:"+path)
	}

	// 3. SECURITY: no implicit ~/.config/solana/id.json fallback.
	return nil, fmt.Errorf(
		"signer yapılandırılmamış: SOLANA_PRIVATE_KEY veya SOLANA_KEYPAIR gerekli",
	)
}

func newValidatedSigner(
	privateKey solana.PrivateKey,
	source string,
) (*Signer, error) {
	publicKey := privateKey.PublicKey()

	return &Signer{
		privateKey: privateKey,
		publicKey:  publicKey,
		source:     source,
	}, nil
}

func (s *Signer) PublicKey() solana.PublicKey {
	return s.publicKey
}

func (s *Signer) PrivateKey() solana.PrivateKey {
	return s.privateKey
}

func (s *Signer) Source() string {
	return s.source
}
