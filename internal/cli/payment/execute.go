package payment

import (
	"fmt"

	"github.com/mucize/mios/internal/payment"
	"github.com/mucize/mios/internal/proposal"
)

// ExecuteCommand payment execute komutunu temsil eder
type ExecuteCommand struct {
	paymentBuilder *payment.Builder
	proposalBuilder *proposal.ProposalBuilder
	executeService  *payment.ExecuteService
}

// NewExecuteCommand yeni bir payment execute komutu oluşturur
func NewExecuteCommand(paymentBuilder *payment.Builder, proposalBuilder *proposal.ProposalBuilder, executeService *payment.ExecuteService) *ExecuteCommand {
	return &ExecuteCommand{
		paymentBuilder: paymentBuilder,
		proposalBuilder: proposalBuilder,
		executeService:  executeService,
	}
}

// Execute komutunu çalıştırır
func (c *ExecuteCommand) Execute(broadcast bool) error {
	fmt.Println()
	fmt.Println("BLACKMASTER")
	fmt.Println()
	fmt.Println("Product      : MIOS v0.8.0-alpha")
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
	report, err := c.executeService.Execute(prop, broadcast)
	if err != nil {
		return fmt.Errorf("execute hatası: %w", err)
	}

	fmt.Println("Payment Execute")

	fmt.Println()
	fmt.Printf("Proposal ID   : %s\n", report.ProposalID)
	fmt.Printf("Plan ID       : %s\n", report.PlanID)
	fmt.Println()
	fmt.Printf("Validation    : PASS\n")
	
	if broadcast {
		fmt.Printf("Execution     : BROADCAST\n")
	} else {
		fmt.Printf("Execution     : DRY-RUN\n")
	}
	
	fmt.Printf("Transactions  : %d\n", report.Transactions)
	fmt.Printf("Succeeded     : %d\n", report.Succeeded)
	fmt.Printf("Failed        : %d\n", report.Failed)
	fmt.Println()
	fmt.Printf("Result        : %s\n", report.Result)
	fmt.Println()
	
	if broadcast {
		fmt.Printf("Mode          : BROADCAST\n")
		fmt.Printf("Signature     : %s\n", report.Signature)
		fmt.Printf("TxID          : %s\n", report.TxID)
		fmt.Printf("Slot          : %d\n", report.Slot)
		fmt.Printf("Fee           : %f SOL\n", report.Fee)
		fmt.Printf("Explorer      : %s\n", report.ExplorerURL)
		fmt.Printf("Verification  : %s\n", report.VerificationStatus)
	} else {
		fmt.Printf("Mode          : SIMULATION\n")
	}
	
	fmt.Println()

	return nil
}