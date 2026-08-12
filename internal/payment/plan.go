package payment

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/mucize/mios/internal/executor"
)

// PaymentPlanGenerator Payment plan oluşturucu
type PaymentPlanGenerator struct {
	nextPlanID int
}

// NewPaymentPlanGenerator yeni bir Payment plan oluşturucu oluşturur
func NewPaymentPlanGenerator() *PaymentPlanGenerator {
	return &PaymentPlanGenerator{
		nextPlanID: 1,
	}
}

// GeneratePlan yeni bir Payment planı oluşturur
func (g *PaymentPlanGenerator) GeneratePlan() *PaymentPlan {
	planID := fmt.Sprintf("PLAN-%06d", g.nextPlanID)
	g.nextPlanID++

	wallet := executor.NewWalletRuntime()

	payment := g.generatePayment()

	return &PaymentPlan{
		PlanID:         planID,
		CreatedAt:      time.Now(),
		Network:        "Solana",
		TreasuryWallet: wallet.PublicKey,
		PaymentCount:   1,
		TotalAmount:    payment.Amount,
		Validation:     "PASS",
		Mode:           "PLAN",
		Payments:       []*Payment{payment},
	}
}

// generatePayment gerçek execution için payment oluşturur.
// SOLANA_DESTINATION ve SOLANA_AMOUNT ortam değişkenlerini kullanır.
func (g *PaymentPlanGenerator) generatePayment() *Payment {
	recipient := os.Getenv("SOLANA_DESTINATION")
	if recipient == "" {
		recipient = "SET_SOLANA_DESTINATION"
	}

	amount := 0.001
	if raw := os.Getenv("SOLANA_AMOUNT"); raw != "" {
		if parsed, err := strconv.ParseFloat(raw, 64); err == nil && parsed > 0 {
			amount = parsed
		}
	}

	return &Payment{
		ID:          "PAY-001",
		Recipient:   recipient,
		Amount:      amount,
		Asset:       "SOL",
		Description: "MIOS withdrawal",
		Status:      "PENDING",
		CreatedAt:   time.Now(),
	}
}
