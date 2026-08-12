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
		Network:        "devnet",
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
// Demo modu için MIOS_DEMO=1 ayarlanabilir; bu durumda gerçek transfer yapılmaz.
func (g *PaymentPlanGenerator) generatePayment() (*Payment, error) {
	recipient := os.Getenv("SOLANA_DESTINATION")
	amount := 0.001

	demo := os.Getenv("MIOS_DEMO") == "1" || os.Getenv("MIOS_DEMO") == "true"

	if !demo && recipient == "" {
		return nil, fmt.Errorf("SOLANA_DESTINATION environment variable is required for production plan; set MIOS_DEMO=1 for dry-run demo")
	}

	if recipient == "" {
		recipient = "MIOS_DEMO_DESTINATION"
	}

	if raw := os.Getenv("SOLANA_AMOUNT"); raw != "" {
		if parsed, err := strconv.ParseFloat(raw, 64); err == nil && parsed > 0 {
			amount = parsed
		} else if err != nil {
			return nil, fmt.Errorf("SOLANA_AMOUNT invalid: %w", err)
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
	}, nil
}
