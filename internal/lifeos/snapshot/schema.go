package snapshot

import "time"

type CashFlow struct {
	Income float64

	Expense float64
}

type FinancialSnapshot struct {
	ID string

	CreatedAt time.Time

	NetWorth float64

	CashFlow CashFlow

	WalletCount int

	TransactionCount int

	FeesPaid float64

	RiskScore float64

	SubscriptionCount int
}
