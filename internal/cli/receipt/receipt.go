package receipt

import (
	"fmt"

	"github.com/mucize/mios/internal/executor"
	"github.com/mucize/mios/internal/payment"
	"github.com/mucize/mios/internal/proposal"
	"github.com/mucize/mios/internal/receipt"
)

// ReceiptCommand payment receipt komutunu temsil eder
type ReceiptCommand struct {
	paymentBuilder  *payment.Builder
	proposalBuilder *proposal.ProposalBuilder
	executeService  *payment.ExecuteService
	receiptBuilder  *receipt.ReceiptBuilder
}

// NewReceiptCommand yeni bir payment receipt komutu oluşturur
func NewReceiptCommand(paymentBuilder *payment.Builder, proposalBuilder *proposal.ProposalBuilder, executeService *payment.ExecuteService, receiptBuilder *receipt.ReceiptBuilder) *ReceiptCommand {
	return &ReceiptCommand{
		paymentBuilder:  paymentBuilder,
		proposalBuilder: proposalBuilder,
		executeService:  executeService,
		receiptBuilder:  receiptBuilder,
	}
}

// Execute komutunu çalıştırır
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
	if len(plan.Payments) == 0 {
		return fmt.Errorf("payment plan boş")
	}

	firstPayment := plan.Payments[0]

	prop, err := c.proposalBuilder.Build(
		"",
		plan.PlanID,
		plan.Network,
		plan.TreasuryWallet,
		firstPayment.Recipient,
		firstPayment.Amount,
		plan.PaymentCount,
	)
	if err != nil {
		return fmt.Errorf("proposal oluşturma hatası: %w", err)
	}

	// Execute
	report, err := c.executeService.Execute(prop, true)
	if err != nil {
		return fmt.Errorf("execute hatası: %w", err)
	}

	// Receipt oluştur
	rcpt, err := c.receiptBuilder.BuildFromExecutionReport(report)
	if err != nil {
		return fmt.Errorf("receipt oluşturma hatası: %w", err)
	}

	// Audit oluştur
	auditLedger := executor.NewAuditLedger()
	audit := auditLedger.RecordFromExecutionReport(report, rcpt.ReceiptID)

	fmt.Println("Payment Receipt")
	fmt.Println()
	fmt.Printf("Receipt ID    : %s\n", rcpt.ReceiptID)
	fmt.Printf("Proposal ID   : %s\n", rcpt.ProposalID)
	fmt.Printf("Plan ID       : %s\n", rcpt.PlanID)
	fmt.Printf("CFEL ID       : %s\n", rcpt.CFELID)
	fmt.Printf("Audit ID      : %s\n", audit.AuditID)
	fmt.Println()
	fmt.Printf("Transactions  : %d\n", rcpt.Transactions)
	fmt.Printf("Succeeded     : %d\n", rcpt.Succeeded)
	fmt.Printf("Failed        : %d\n", rcpt.Failed)
	fmt.Println()
	fmt.Printf("Destination   : %s\n", rcpt.Destination)
	fmt.Printf("Amount        : %.9f SOL\n", rcpt.Amount)
	fmt.Printf("Fee           : %.9f SOL\n", rcpt.Fee)
	fmt.Println()
	fmt.Printf("Signature     : %s\n", rcpt.Signature)
	fmt.Printf("TxID          : %s\n", rcpt.TxID)
	fmt.Printf("Slot          : %d\n", rcpt.Slot)
	fmt.Printf("Network       : %s\n", rcpt.Network)
	fmt.Println()
	fmt.Printf("Result        : %s\n", rcpt.Result)
	fmt.Printf("Status        : %s\n", rcpt.VerificationStatus)
	fmt.Printf("Explorer      : %s\n", rcpt.ExplorerURL)
	fmt.Println()

	return nil
}
