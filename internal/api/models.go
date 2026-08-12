package api

import "time"

// UserRequest represents a withdrawal request submitted by a user.
type UserRequest struct {
	ID           string    `json:"id"`
	Destination  string    `json:"destination"`
	Amount       float64   `json:"amount"`
	Network      string    `json:"network"`
	Status       string    `json:"status"`
	Confirmation string    `json:"confirmation,omitempty"`
	MetaErr      string    `json:"meta_err,omitempty"`
	Source       string    `json:"source,omitempty"`
	Fee          float64   `json:"fee,omitempty"`
	Error        string    `json:"error,omitempty"`
	PaymentID    string    `json:"payment_id,omitempty"`
	PlanID       string    `json:"plan_id,omitempty"`
	ProposalID   string    `json:"proposal_id,omitempty"`
	Signature    string    `json:"signature,omitempty"`
	TxID         string    `json:"tx_id,omitempty"`
	Slot         int64     `json:"slot,omitempty"`
	CFELID       string    `json:"cfel_id,omitempty"`
	ReceiptID    string    `json:"receipt_id,omitempty"`
	AuditID      string    `json:"audit_id,omitempty"`
	ExplorerURL  string    `json:"explorer_url,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	CompletedAt  time.Time `json:"completed_at,omitempty"`
}

// PaymentRequest is the body for POST /payments and POST /transactions.
type PaymentRequest struct {
	RequestID   string  `json:"request_id,omitempty"`
	Destination string  `json:"destination"`
	Amount      float64 `json:"amount"`
}

// PaymentResponse is the response for a created payment.
type PaymentResponse struct {
	RequestID   string `json:"request_id"`
	PaymentID   string `json:"payment_id"`
	PlanID      string `json:"plan_id"`
	ProposalID  string `json:"proposal_id"`
	Destination string `json:"destination"`
	Amount      string `json:"amount"`
	Network     string `json:"network"`
	Status      string `json:"status"`
}

// TransactionResponse is the response for a submitted transaction.
type TransactionResponse struct {
	RequestID    string `json:"request_id"`
	Signature    string `json:"signature"`
	TxID         string `json:"tx_id"`
	Slot         int64  `json:"slot"`
	Confirmation string `json:"confirmation"`
	MetaErr      string `json:"meta_err"`
	Source       string `json:"source"`
	Network      string `json:"network"`
	Destination  string `json:"destination"`
	Amount       string `json:"amount"`
	Fee          string `json:"fee"`
	Status       string `json:"status"`
	CFELID       string `json:"cfel_id"`
	ReceiptID    string `json:"receipt_id"`
	AuditID      string `json:"audit_id"`
	ExplorerURL  string `json:"explorer_url"`
}
