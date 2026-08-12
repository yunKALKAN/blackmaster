package payment

import "time"

// Payment Payment yapısı
type Payment struct {
	ID          string    `json:"id"`
	Recipient   string    `json:"recipient"`
	Amount      float64   `json:"amount"`
	Asset       string    `json:"asset"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// PaymentPlan Payment planı
type PaymentPlan struct {
	PlanID         string     `json:"plan_id"`
	CreatedAt      time.Time  `json:"created_at"`
	Network        string     `json:"network"`
	TreasuryWallet string     `json:"treasury_wallet"`
	PaymentCount   int        `json:"payment_count"`
	TotalAmount    float64    `json:"total_amount"`
	Validation     string     `json:"validation"`
	Mode           string     `json:"mode"`
	Payments       []*Payment `json:"payments"`
}

// Proposal Payment proposal'ı
type Proposal struct {
	ProposalID   string  `json:"proposal_id"`
	Source       string  `json:"source"`
	Amount       float64 `json:"amount"`
	Signer       string  `json:"signer"`
	Threshold    int     `json:"threshold"`
	NonceAccount string  `json:"nonce_account"`
}
