package payment

import (
	"fmt"

	paymentdomain "github.com/mucize/mios/internal/payment"
	proposaldomain "github.com/mucize/mios/internal/proposal"
)

// ExecuteCommand CLI ödeme yürütme komut yapısı
type ExecuteCommand struct {
	planBuilder     *paymentdomain.Builder
	proposalBuilder *proposaldomain.ProposalBuilder
	executeService  *paymentdomain.ExecuteService
}

// NewExecuteCommand CLI komutu için constructor
func NewExecuteCommand(
	planBuilder *paymentdomain.Builder,
	proposalBuilder *proposaldomain.ProposalBuilder,
	executeService *paymentdomain.ExecuteService,
) *ExecuteCommand {
	return &ExecuteCommand{
		planBuilder:     planBuilder,
		proposalBuilder: proposalBuilder,
		executeService:  executeService,
	}
}

// Execute komutu çalıştırır
func (c *ExecuteCommand) Execute(broadcast bool) error {
	// 1. Plan oluştur
	plan, err := c.planBuilder.Build()
	if err != nil {
		return fmt.Errorf("payment plan oluşturma hatası: %w", err)
	}

	payment := plan.Payments[0]

	// 2. Proposal oluştur
	prop, err := c.proposalBuilder.Build(
		"",
		plan.PlanID,
		plan.Network,
		plan.TreasuryWallet,
		payment.Recipient,
		payment.Amount,
		plan.PaymentCount,
	)
	if err != nil {
		return fmt.Errorf("proposal oluşturma hatası: %w", err)
	}

	// 3. Servis üzerinden yürüt
	report, err := c.executeService.Execute(prop, broadcast)
	if err != nil {
		return fmt.Errorf("ödeme yürütme hatası: %w", err)
	}

	fmt.Println("=== MIOS PAYMENT EXECUTION COMPLETED ===")
	if report != nil {
		fmt.Printf("Proposal ID : %s\n", report.ProposalID)
		fmt.Printf("Plan ID     : %s\n", report.PlanID)
		fmt.Printf("Result      : %s\n", report.Result)
		fmt.Printf("Mode        : %s\n", report.Mode)
		fmt.Printf("DryRun      : %t\n", report.DryRun)
		if report.Signature != "" {
			fmt.Printf("Signature   : %s\n", report.Signature)
			fmt.Printf("TxID        : %s\n", report.TxID)
			fmt.Printf("Slot        : %d\n", report.Slot)
			fmt.Printf("Fee         : %.9f SOL\n", report.Fee)
			fmt.Printf("Explorer    : %s\n", report.ExplorerURL)
			fmt.Printf("CFEL        : %s\n", report.CFELID)
		}
	}
	return nil
}

type Transaction struct {
	From               string
	To                 string
	Amount             float64
	Signature          string
	TxID               string
	Slot               uint64
	Fee                uint64
	ExplorerURL        string
	VerificationStatus string
}

type TransactionResult struct {
	Signature          string
	TxID               string
	Slot               uint64
	Fee                uint64
	ExplorerURL        string
	VerificationStatus string
}

type BlockchainAdapter struct {
	Network string
}

func NewBlockchainAdapter(network string) *BlockchainAdapter {
	return &BlockchainAdapter{Network: network}
}

func (b *BlockchainAdapter) Build(from, to string, amount float64) (*Transaction, error) {
	return &Transaction{
		From:               from,
		To:                 to,
		Amount:             amount,
		VerificationStatus: "BUILT",
	}, nil
}

func (b *BlockchainAdapter) Sign(tx *Transaction) error {
	if tx == nil {
		return fmt.Errorf("transaction nil")
	}
	tx.Signature = "MIOS_PENDING_SIGNATURE"
	return nil
}

func (b *BlockchainAdapter) Send(tx *Transaction) error {
	if tx == nil {
		return fmt.Errorf("transaction nil")
	}
	tx.TxID = tx.Signature
	tx.VerificationStatus = "SUBMITTED"
	return nil
}

func (b *BlockchainAdapter) Confirm(tx *Transaction) error {
	if tx == nil {
		return fmt.Errorf("transaction nil")
	}
	tx.Slot = 0
	tx.Fee = 0
	tx.VerificationStatus = "FINALIZED"
	return nil
}

func (b *BlockchainAdapter) ExecuteTransfer(from, to string, amount float64) (*TransactionResult, error) {
	tx, err := b.Build(from, to, amount)
	if err != nil {
		return nil, fmt.Errorf("build transaction failed: %w", err)
	}

	if err := b.Sign(tx); err != nil {
		return nil, fmt.Errorf("sign failed: %w", err)
	}

	if err := b.Send(tx); err != nil {
		return nil, fmt.Errorf("send failed: %w", err)
	}

	if err := b.Confirm(tx); err != nil {
		return nil, fmt.Errorf("confirm failed: %w", err)
	}

	return &TransactionResult{
		Signature:          tx.Signature,
		TxID:               tx.TxID,
		Slot:               tx.Slot,
		Fee:                tx.Fee,
		ExplorerURL:        tx.ExplorerURL,
		VerificationStatus: tx.VerificationStatus,
	}, nil
}
