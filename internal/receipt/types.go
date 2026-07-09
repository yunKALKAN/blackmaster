package receipt

import "time"

// Receipt Payment receipt'ı
type Receipt struct {
	ReceiptID          string    `json:"receipt_id"`
	ProposalID         string    `json:"proposal_id"`
	PlanID             string    `json:"plan_id"`
	CreatedAt          time.Time `json:"created_at"`
	Result             string    `json:"result"`
	Transactions       int       `json:"transactions"`
	Succeeded          int       `json:"succeeded"`
	Failed             int       `json:"failed"`
	Version            string    `json:"version"`
	Mode               string    `json:"mode"`
	Signature          string    `json:"signature"`
	ExplorerURL        string    `json:"explorer_url"`
	Slot               uint64    `json:"slot"`
	Fee                float64   `json:"fee"`
	VerificationStatus string    `json:"verification_status"`
}