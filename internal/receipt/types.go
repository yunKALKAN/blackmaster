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
	TxID               string    `json:"tx_id"`
	ExplorerURL        string    `json:"explorer_url"`
	Slot               uint64    `json:"slot"`
	Fee                float64   `json:"fee"`
	Network            string    `json:"network"`
	Destination        string    `json:"destination"`
	Amount             float64   `json:"amount"`
	VerificationStatus string    `json:"verification_status"`
	CFELID             string    `json:"cfel_id"`
}
