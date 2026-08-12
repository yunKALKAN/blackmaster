package executor

type ExecuteRequest struct {
	ProposalID   string
	PlanID       string
	Transactions int
	DryRun       bool
}

type TransactionResult struct {
	Signature          string
	TxID               string
	Slot               uint64
	Fee                float64
	Confirmation       string
	MetaErr            string
	Source             string
	ExplorerURL        string
	VerificationStatus string
	Mode               string
}

type Execution struct {
	ExecutionID string

	ProposalID string
	PlanID     string

	Transactions int
	Succeeded    int
	Failed       int

	Result string
	Mode   string
	DryRun bool

	Signature string
	TxID      string
	Slot      uint64
	Fee       float64

	Source      string
	Network     string
	Destination string
	Amount      float64

	Confirmation string
	MetaErr      string
	ExplorerURL  string

	VerificationStatus string
	CFELID             string
	ReceiptID          string
	AuditID            string
}

type ExecutionReport struct {
	ExecutionID string

	ProposalID string
	PlanID     string

	Status string
	Result string

	Mode   string
	DryRun bool

	Signature string
	TxID      string

	Slot uint64
	Fee  float64

	Source      string
	Network     string
	Destination string
	Amount      float64

	Confirmation string
	MetaErr      string
	ExplorerURL  string

	Transactions int
	Succeeded    int
	Failed       int

	VerificationStatus string
	CFELID             string
	ReceiptID          string
	AuditID            string
}
