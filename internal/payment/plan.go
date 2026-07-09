package payment

import (
	"fmt"
	"time"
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

	// MVP için örnek ödemeler
	payments := g.generateSamplePayments()

	totalAmount := 0.0
	for _, payment := range payments {
		totalAmount += payment.Amount
	}

	return &PaymentPlan{
		PlanID:        planID,
		CreatedAt:     time.Now(),
		Network:       "Solana",
		TreasuryWallet: "HazineMerkezWalletAddress",
		PaymentCount:  len(payments),
		TotalAmount:   totalAmount,
		Validation:    "PASS",
		Mode:          "PLAN",
		Payments:      payments,
	}
}

// generateSamplePayments MVP için örnek ödemeler oluşturur
func (g *PaymentPlanGenerator) generateSamplePayments() []*Payment {
	payments := make([]*Payment, 0)

	// Örnek ödemeler
	payments = append(payments, &Payment{
		ID:          "PAY-001",
		Recipient:   "Wallet-001",
		Amount:      1000.0,
		Asset:       "SOL",
		Description: "Operasyonel ödeme",
		Status:      "PENDING",
		CreatedAt:   time.Now(),
	})

	payments = append(payments, &Payment{
		ID:          "PAY-002",
		Recipient:   "Wallet-002",
		Amount:      500.0,
		Asset:       "SOL",
		Description: "Personel ödemesi",
		Status:      "PENDING",
		CreatedAt:   time.Now(),
	})

	payments = append(payments, &Payment{
		ID:          "PAY-003",
		Recipient:   "Wallet-003",
		Amount:      250.0,
		Asset:       "SOL",
		Description: "Hizmet bedeli",
		Status:      "PENDING",
		CreatedAt:   time.Now(),
	})

	return payments
}