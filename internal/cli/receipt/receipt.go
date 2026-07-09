package receipt

import (
	"fmt"

	"github.com/mucize/mios/internal/payment"
	"github.com/mucize/mios/internal/proposal"
	"github.com/mucize/mios/internal/receipt"
)

// ReceiptCommand payment receipt komutunu temsil eder
type ReceiptCommand struct {
	paymentBuilder *payment.Builder
	proposalBuilder *proposal.ProposalBuilder
	executeService  *payment.ExecuteService
	receiptBuilder  *receipt.ReceiptBuilder
}

// NewReceiptCommand yeni bir payment receipt komutu oluşturur
func NewReceiptCommand(paymentBuilder *payment.Builder, proposalBuilder *proposal.ProposalBuilder, executeService *payment.ExecuteService, receiptBuilder *receipt.ReceiptBuilder) *ReceiptCommand {
	return &ReceiptCommand{
		paymentBuilder: paymentBuilder,
		proposalBuilder: proposalBuilder,
		executeService:  executeService,
		receiptBuilder:  receiptBuilder,
	}
}

// Execute komutu çalıştırır
func (c *ReceiptCommand) Execute() error {
	fmt.Println()
	fmt.Println("BLACKMASTER")
	fmt.Println()
	fmt.Println("Product      : MIOS v0.7.0")
	fmt.Println("Architecture : v3.2")
	fmt.Println("Environment  : DEVNET")
	fmt.Println()
	fmt.Println("--------------------------------")
	fmt.Println()

	// Payment planı oluştur
	plan, err := c.paymentBuilder.Build()
	if err != nil {
		return fmt.Errorf("payment plan oluşturma hatası: %w", err)
	}

	// Proposal oluştur
	prop, err := c.proposalBuilder.Build("", plan.PlanID, plan.Network, plan.TreasuryWallet, plan.PaymentCount)
	if err != nil {
		return fmt.Errorf("proposal oluşturma hatası: %w", err)
	}

	// Execute
	report, err := c.executeService.Execute(prop, true)
	if err != nil {
		return fmt.Errorf("execute hatası: %w", err)
	}

	// Receipt oluştur
	receipt, err := c.receiptBuilder.BuildFromExecutionReport(report)
	if err != nil {
		return fmt.Errorf("receipt oluşturma hatası: %w", err)
	}

	fmt.Println("Payment Receipt")

	fmt.Println()
	fmt.Printf("Receipt ID    : %s\n", receipt.ReceiptID)
	fmt.Printf("Proposal ID   : %s\n", receipt.ProposalID)
	fmt.Printf("Plan ID       : %s\n", receipt.PlanID)
	fmt.Println()
	fmt.Printf("Transactions  : %d\n", receipt.Transactions)
	fmt.Printf("Succeeded     : %d\n", receipt.Succeeded)
	fmt.Printf("Failed        : %d\n", receipt.Failed)
	fmt.Println()
	fmt.Printf("Result        : %s\n", receipt.Result)
	fmt.Println()
	fmt.Printf("Mode          : %s\n", receipt.Mode)
	fmt.Println()

	return nil
}