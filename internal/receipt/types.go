package receipt

import "time"

// Receipt Payment receipt'ı
type Receipt struct {
	ReceiptID          string    `json:"receipt_id"`
	RequestID          string    `json:"request_id,omitempty"`
	PaymentID          string    `json:"payment_id,omitempty"`
	PlanID             string    `json:"plan_id"`
	ProposalID         string    `json:"proposal_id"`
	ExecutionID        string    `json:"execution_id,omitempty"`
	Signature          string    `json:"signature"`
	TxID               string    `json:"tx_id"`
	Slot               uint64    `json:"slot"`
	Fee                float64   `json:"fee"`
	Network            string    `json:"network"`
	Destination        string    `json:"destination"`
	Amount             float64   `json:"amount"`
	ExplorerURL        string    `json:"explorer_url"`
	VerificationStatus string    `json:"verification_status"`
	CFELID             string    `json:"cfel_id"`
	AuditID            string    `json:"audit_id,omitempty"`
	Result             string    `json:"result"`
	Transactions       int       `json:"transactions"`
	Succeeded          int       `json:"succeeded"`
	Failed             int       `json:"failed"`
	Version            string    `json:"version"`
	Mode               string    `json:"mode"`
	CreatedAt          time.Time `json:"created_at"`
}
