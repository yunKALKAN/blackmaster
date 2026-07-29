package executor

import (
	"fmt"
	"time"
)

type BlockchainAdapter struct {
	network string
	chain   string
	rpcURL  string
}

type Transaction struct {
	From   string
	To     string
	Amount float64

	Signature string
	TxID      string
	Slot      uint64
	Fee       float64

	ExplorerURL        string
	VerificationStatus string
}

func NewBlockchainAdapter(network, chain, rpcURL string) *BlockchainAdapter {
	return &BlockchainAdapter{
		network: network,
		chain:   chain,
		rpcURL:  rpcURL,
	}
}

func (b *BlockchainAdapter) Build(from string, to string, amount float64) (*Transaction, error) {
	if from == "" {
		return nil, fmt.Errorf("sender missing")
	}

	return &Transaction{
		From:               from,
		To:                 to,
		Amount:             amount,
		Fee:                5000,
		VerificationStatus: "CREATED",
	}, nil
}

func (b *BlockchainAdapter) Sign(tx *Transaction) error {
	if tx == nil {
		return fmt.Errorf("transaction nil")
	}

	tx.Signature = fmt.Sprintf("SIM-%d", time.Now().UnixNano())
	tx.VerificationStatus = "SIGNED"

	return nil
}

func (b *BlockchainAdapter) Send(tx *Transaction) error {
	if tx == nil {
		return fmt.Errorf("transaction nil")
	}

	if tx.Signature == "" {
		return fmt.Errorf("unsigned transaction")
	}

	tx.TxID = tx.Signature
	tx.Slot = uint64(time.Now().Unix())
	tx.ExplorerURL = "https://explorer.solana.com/tx/" + tx.TxID
	tx.VerificationStatus = "SUBMITTED"

	return nil
}

func (b *BlockchainAdapter) Confirm(tx *Transaction) error {
	if tx == nil {
		return fmt.Errorf("transaction nil")
	}

	if tx.TxID == "" {
		return fmt.Errorf("missing txid")
	}

	tx.VerificationStatus = "FINALIZED"

	return nil
}
