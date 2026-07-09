package executor

import "time"

// ExecuteRequest Execute girdi sözleşmesi
type ExecuteRequest struct {
	ProposalID   string
	PlanID       string
	Transactions int
	DryRun       bool
}

// Execution Execution işlemi
type Execution struct {
	ExecutionID        string    `json:"execution_id"`
	ProposalID         string    `json:"proposal_id"`
	PlanID             string    `json:"plan_id"`
	StartedAt          time.Time `json:"started_at"`
	CompletedAt        time.Time `json:"completed_at"`
	DryRun             bool      `json:"dry_run"`
	Transactions       int       `json:"transactions"`
	Succeeded          int       `json:"succeeded"`
	Failed             int       `json:"failed"`
	Result             string    `json:"result"`
	Mode               string    `json:"mode"`
	Signature          string    `json:"signature"`
	TxID               string    `json:"tx_id"`
	Slot               uint64    `json:"slot"`
	Fee                float64   `json:"fee"`
	ExplorerURL        string    `json:"explorer_url"`
	VerificationStatus string    `json:"verification_status"`
}

// ExecutionReport Execute çıktı sözleşmesi
type ExecutionReport struct {
	ProposalID         string `json:"proposal_id"`
	PlanID             string `json:"plan_id"`
	Transactions       int    `json:"transactions"`
	Succeeded          int    `json:"succeeded"`
	Failed             int    `json:"failed"`
	DryRun             bool   `json:"dry_run"`
	Result             string `json:"result"`
	Signature          string `json:"signature"`
	TxID               string `json:"tx_id"`
	Slot               uint64 `json:"slot"`
	Fee                float64 `json:"fee"`
	ExplorerURL        string `json:"explorer_url"`
	VerificationStatus string `json:"verification_status"`
}