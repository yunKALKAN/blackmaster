package payment

import (
	"fmt"

	"github.com/mucize/mios/internal/payment"
)

// BuildCommand payment build komutunu temsil eder
type BuildCommand struct {
	builder *payment.Builder
}

// NewBuildCommand yeni bir payment build komutu oluşturur
func NewBuildCommand(builder *payment.Builder) *BuildCommand {
	return &BuildCommand{
		builder: builder,
	}
}

// Execute komutu çalıştırır
func (c *BuildCommand) Execute() error {
	fmt.Println()
	fmt.Println("BLACKMASTER")
	fmt.Println()
	fmt.Println("Product      : MIOS v0.4.0")
	fmt.Println("Architecture : v3.2")
	fmt.Println("Environment  : DEVNET")
	fmt.Println()
	fmt.Println("--------------------------------")
	fmt.Println()

	// Payment planı oluştur
	plan, err := c.builder.Build()
	if err != nil {
		return fmt.Errorf("payment plan oluşturma hatası: %w", err)
	}

	fmt.Println("Payment Plan")
	fmt.Println()
	fmt.Printf("Plan ID       : %s\n", plan.PlanID)
	fmt.Printf("Payments      : %d\n", plan.PaymentCount)
	fmt.Printf("Total Amount  : %.9f %s\n", plan.TotalAmount, plan.Payments[0].Asset)
	fmt.Printf("Destination   : %s\n", plan.Payments[0].Recipient)
	fmt.Printf("Amount        : %.9f %s\n", plan.Payments[0].Amount, plan.Payments[0].Asset)
	fmt.Printf("Network       : %s\n", plan.Network)
	fmt.Printf("Validation    : %s\n", plan.Validation)
	fmt.Println()
	fmt.Printf("Mode          : %s\n", plan.Mode)
	fmt.Println()

	return nil
}
