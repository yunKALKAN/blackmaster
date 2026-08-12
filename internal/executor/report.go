package executor

// ReportGenerator Execution raporu oluşturucu
type ReportGenerator struct{}

// NewReportGenerator yeni ReportGenerator oluşturur
func NewReportGenerator() *ReportGenerator {
	return &ReportGenerator{}
}

// GenerateReport Execution -> ExecutionReport
func (r *ReportGenerator) GenerateReport(
	execution *Execution,
) *ExecutionReport {

	if execution == nil {
		return &ExecutionReport{
			Result: "FAILED",
		}
	}

	return &ExecutionReport{

		// Identity
		ProposalID: execution.ProposalID,
		PlanID:     execution.PlanID,

		// Execution
		Transactions: execution.Transactions,
		Succeeded:    execution.Succeeded,
		Failed:       execution.Failed,

		DryRun: execution.DryRun,
		Mode:   execution.Mode,

		Result: execution.Result,

		// Blockchain Evidence
		Signature: execution.Signature,
		TxID:      execution.TxID,

		Slot: execution.Slot,

		Fee: execution.Fee,

		Source:      execution.Source,
		Network:     execution.Network,
		Destination: execution.Destination,
		Amount:      execution.Amount,

		Confirmation: execution.Confirmation,
		MetaErr:      execution.MetaErr,
		ExplorerURL:  execution.ExplorerURL,

		// Verification
		VerificationStatus: execution.VerificationStatus,

		// Evidence IDs
		CFELID:    execution.CFELID,
		ReceiptID: execution.ReceiptID,
		AuditID:   execution.AuditID,
	}
}
