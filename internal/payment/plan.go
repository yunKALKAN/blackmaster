package payment

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"time"

	"github.com/mucize/mios/internal/config"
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
func (g *PaymentPlanGenerator) GeneratePlan() (*PaymentPlan, error) {
	planID := fmt.Sprintf("PLAN-%06d", g.nextPlanID)
	g.nextPlanID++

	wallet := executor.NewWalletRuntime()

	payment, err := g.generatePayment()
	if err != nil {
		return nil, err
	}

	return &PaymentPlan{
		PlanID:         planID,
		CreatedAt:      time.Now(),
		Network:        config.GetNetwork(),
		TreasuryWallet: wallet.PublicKey,
		PaymentCount:   1,
		TotalAmount:    payment.Amount,
		Validation:     "PASS",
		Mode:           "PLAN",
		Payments:       []*Payment{payment},
	}, nil
}

// generatePayment gerçek execution için payment oluşturur.
// SOLANA_DESTINATION ve SOLANA_AMOUNT ortam değişkenlerini kullanır.
func (g *PaymentPlanGenerator) generatePayment() (*Payment, error) {
	recipient := os.Getenv("SOLANA_DESTINATION")
	if recipient == "" {
		return nil, fmt.Errorf("SOLANA_DESTINATION environment variable is required")
	}

	amount := 0.001
	if raw := os.Getenv("SOLANA_AMOUNT"); raw != "" {
		parsed, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, fmt.Errorf("SOLANA_AMOUNT invalid: %w", err)
		}
		if parsed <= 0 || !isFinite(parsed) {
			return nil, fmt.Errorf("SOLANA_AMOUNT must be positive and finite")
		}
		amount = parsed
	}

	return &Payment{
		ID:          "PAY-001",
		Recipient:   recipient,
		Amount:      amount,
		Asset:       "SOL",
		Description: "MIOS withdrawal",
		Status:      "PENDING",
		CreatedAt:   time.Now(),
	}, nil
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
