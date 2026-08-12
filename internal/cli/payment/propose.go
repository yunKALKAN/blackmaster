package payment

import (
	"fmt"

	"github.com/mucize/mios/internal/payment"
	"github.com/mucize/mios/internal/proposal"
)

// ProposeCommand payment propose komutunu temsil eder
type ProposeCommand struct {
	planBuilder     *payment.Builder
	proposalBuilder *proposal.ProposalBuilder
	validator       *proposal.Validator
}

// NewProposeCommand yeni bir payment propose komutu oluşturur
func NewProposeCommand(planBuilder *payment.Builder, proposalBuilder *proposal.ProposalBuilder, validator *proposal.Validator) *ProposeCommand {
	return &ProposeCommand{
		planBuilder:     planBuilder,
		proposalBuilder: proposalBuilder,
		validator:       validator,
	}
}

// Execute komutu çalıştırır
func (c *ProposeCommand) Execute() error {
	fmt.Println()
	fmt.Println("BLACKMASTER")
	fmt.Println()
	fmt.Println("Product      : MIOS v0.5.0")
	fmt.Println("Architecture : v3.2")
	fmt.Println("Environment  : DEVNET")
	fmt.Println()
	fmt.Println("--------------------------------")
	fmt.Println()

	// Payment planı oluştur
	plan, err := c.planBuilder.Build()
	if err != nil {
		return fmt.Errorf("payment plan oluşturma hatası: %w", err)
	}

	payment := plan.Payments[0]

	// Proposal oluştur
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

	// Proposal doğrula
	if err := c.validator.Validate(prop); err != nil {
		return fmt.Errorf("proposal doğrulama hatası: %w", err)
	}

	fmt.Println("Payment Proposal")
	fmt.Println()
	fmt.Printf("Proposal ID    : %s\n", prop.ProposalID)
	fmt.Printf("Source Plan    : %s\n", prop.SourcePlanID)
	fmt.Printf("Treasury       : %s\n", prop.TreasuryWallet)
	fmt.Printf("Destination    : %s\n", prop.Destination)
	fmt.Printf("Amount         : %.9f SOL\n", prop.Amount)
	fmt.Printf("Payments        : %d\n", prop.PaymentCount)
	fmt.Printf("Validation      : %s\n", prop.Validation)
	fmt.Printf("Ready           : %s\n", func() string {
		if prop.Ready {
			return "YES"
		}
		return "NO"
	}())
	fmt.Println()
	fmt.Printf("Mode            : %s\n", prop.Mode)
	fmt.Println()

	return nil
}
