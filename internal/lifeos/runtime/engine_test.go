package runtime

import (
	"testing"
	"time"

	"github.com/mucize/mios/internal/lifeos/leakage"
	"github.com/mucize/mios/internal/lifeos/snapshot"
)

func TestLifeOS_Runtime_Analyze(t *testing.T) {

	engine := NewEngine()

	userSnapshot := snapshot.FinancialSnapshot{

		ID: "USER-001",

		CreatedAt: time.Now(),

		NetWorth: 50000,

		CashFlow: snapshot.CashFlow{
			Income:  5000,
			Expense: 2500,
		},

		WalletCount:       3,
		TransactionCount:  120,
		FeesPaid:          35,
		RiskScore:         20,
		SubscriptionCount: 2,
	}

	transactions := []leakage.Transaction{

		{
			Type:     "PAYMENT",
			Amount:   25,
			Fee:      1,
			Category: "subscription",
		},

		{
			Type:     "TRANSFER",
			Amount:   100,
			Fee:      10,
			Category: "network",
		},
	}

	report := engine.Analyze(
		userSnapshot,
		transactions,
	)

	if report.Score <= 0 {
		t.Fatal("life score üretilemedi")
	}

	if report.Status == "" {
		t.Fatal("status boş")
	}

	t.Log("====== MIOS LIFEOS REPORT ======")

	t.Logf(
		"Score: %.0f",
		report.Score,
	)

	t.Logf(
		"Status: %s",
		report.Status,
	)

	t.Logf(
		"Findings: %d",
		len(report.Findings),
	)

	t.Logf(
		"Actions: %d",
		len(report.Actions),
	)
}
