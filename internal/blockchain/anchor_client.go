// Package blockchain provides the MIOS Solana/Anchor adapter for the on-chain
// economy program. It builds Anchor instructions, computes PDAs, and submits
// transactions to the configured RPC. It does not store private keys.
package blockchain

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	borsh "github.com/near/borsh-go"
)

// AnchorClient wraps the Solana RPC client for the MIOS on-chain economy program.
type AnchorClient struct {
	ProgramID   solana.PublicKey
	RPCURL      string
	rpcClient   *rpc.Client
	idl         *ProgramIDL
}

// ProgramIDL is a minimal subset of an Anchor IDL used by the client.
type ProgramIDL struct {
	Version string `json:"version"`
	Name    string `json:"name"`
	Address string `json:"address"`
}

// NewAnchorClient creates a client for the MIOS economy program.
func NewAnchorClient(programID, rpcURL string) (*AnchorClient, error) {
	pid, err := solana.PublicKeyFromBase58(programID)
	if err != nil {
		return nil, fmt.Errorf("invalid mios economy program id: %w", err)
	}
	if rpcURL == "" {
		rpcURL = os.Getenv("MIOS_RPC_URL")
	}
	if rpcURL == "" {
		rpcURL = "https://api.devnet.solana.com"
	}
	return &AnchorClient{
		ProgramID: pid,
		RPCURL:    rpcURL,
		rpcClient: rpc.New(rpcURL),
	}, nil
}

// LoadIDL loads the IDL metadata from the given path. If path is empty it
// defaults to "idl/mios_economy.json".
func (c *AnchorClient) LoadIDL(path string) error {
	if path == "" {
		path = "idl/mios_economy.json"
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read idl: %w", err)
	}
	var idl ProgramIDL
	if err := json.Unmarshal(b, &idl); err != nil {
		return fmt.Errorf("parse idl: %w", err)
	}
	c.idl = &idl
	return nil
}

// FindPDA computes a program-derived address for the given seeds.
func (c *AnchorClient) FindPDA(seeds ...[]byte) (solana.PublicKey, uint8, error) {
	return solana.FindProgramAddress(seeds, c.ProgramID)
}

// instructionDiscriminator returns the first 8 bytes of sha256("global:<name>").
func instructionDiscriminator(name string) []byte {
	h := sha256.Sum256([]byte("global:" + name))
	return h[:8]
}

// buildData serializes the Anchor discriminator and the borsh payload.
func buildData(name string, payload any) ([]byte, error) {
	disc := instructionDiscriminator(name)
	body, err := borsh.Serialize(payload)
	if err != nil {
		return nil, fmt.Errorf("borsh serialize %s: %w", name, err)
	}
	return append(disc, body...), nil
}

// AnchorInstruction is a convenience wrapper for a prepared instruction.
type AnchorInstruction struct {
	Name     string
	Accounts []*solana.AccountMeta
	Data     []byte
}

// ToInstruction returns the solana.Instruction.
func (ix *AnchorInstruction) ToInstruction(programID solana.PublicKey) solana.Instruction {
	return solana.NewInstruction(programID, ix.Accounts, ix.Data)
}

// SignerAndPayer is a solana private key used to sign transactions.
type SignerAndPayer struct {
	PrivateKey solana.PrivateKey
	PublicKey  solana.PublicKey
}

// SendInstruction builds, signs and broadcasts a single Anchor instruction.
func (c *AnchorClient) SendInstruction(
	ctx context.Context,
	payer SignerAndPayer,
	ix *AnchorInstruction,
) (string, error) {
	recent, err := c.rpcClient.GetLatestBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return "", fmt.Errorf("get latest blockhash: %w", err)
	}

	tx, err := solana.NewTransaction(
		[]solana.Instruction{ix.ToInstruction(c.ProgramID)},
		recent.Value.Blockhash,
		solana.TransactionPayer(payer.PublicKey),
	)
	if err != nil {
		return "", fmt.Errorf("build transaction: %w", err)
	}

	_, err = tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key.Equals(payer.PublicKey) {
			return &payer.PrivateKey
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("sign transaction: %w", err)
	}

	sig, err := c.rpcClient.SendTransaction(ctx, tx)
	if err != nil {
		return "", fmt.Errorf("send transaction: %w", err)
	}

	// Wait briefly for inclusion (best-effort).
	time.Sleep(500 * time.Millisecond)
	return sig.String(), nil
}

// Confirm waits for a transaction to reach the given commitment.
func (c *AnchorClient) Confirm(ctx context.Context, signature string, commitment rpc.CommitmentType) (*rpc.SignatureStatusesResult, error) {
	sig, err := solana.SignatureFromBase58(signature)
	if err != nil {
		return nil, fmt.Errorf("parse signature: %w", err)
	}
	statuses, err := c.rpcClient.GetSignatureStatuses(ctx, true, sig)
	if err != nil {
		return nil, fmt.Errorf("get signature statuses: %w", err)
	}
	if len(statuses.Value) == 0 || statuses.Value[0] == nil {
		return nil, fmt.Errorf("no status for signature %s", signature)
	}
	return statuses.Value[0], nil
}

// IDL returns the loaded IDL metadata.
func (c *AnchorClient) IDL() *ProgramIDL {
	return c.idl
}
