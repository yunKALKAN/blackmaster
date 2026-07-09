package proposal

import "time"

// Proposal Payment proposal'ı
type Proposal struct {
	ProposalID      string    `json:"proposal_id"`
	SourcePlanID    string    `json:"source_plan_id"`
	CreatedAt       time.Time `json:"created_at"`
	Network         string    `json:"network"`
	TreasuryWallet  string    `json:"treasury_wallet"`
	PaymentCount    int       `json:"payment_count"`
	Validation      string    `json:"validation"`
	Ready           bool      `json:"ready"`
	Version         string    `json:"version"`
	Mode            string    `json:"mode"`
}