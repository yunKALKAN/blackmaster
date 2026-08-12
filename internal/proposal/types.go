package proposal

import "time"

type Proposal struct {
	ProposalID     string    `json:"proposal_id"`
	SourcePlanID   string    `json:"source_plan_id"`
	CreatedAt      time.Time `json:"created_at"`
	Network        string    `json:"network"`
	TreasuryWallet string    `json:"treasury_wallet"`
	Destination    string    `json:"destination"`
	Amount         float64   `json:"amount"`
	PaymentCount   int       `json:"payment_count"`
	Validation     string    `json:"validation"`
	Ready          bool      `json:"ready"`
	Version        string    `json:"version"`
	Mode           string    `json:"mode"`
}
