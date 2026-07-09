package executor

// ReportGenerator Execution raporu oluşturucu
type ReportGenerator struct{}

// NewReportGenerator yeni bir Report oluşturucu oluşturur
func NewReportGenerator() *ReportGenerator {
	return &ReportGenerator{}
}

// GenerateReport Execution'den rapor oluşturur
func (r *ReportGenerator) GenerateReport(execution *Execution) *ExecutionReport {
	return &ExecutionReport{
		ProposalID:         execution.ProposalID,
		PlanID:             execution.PlanID,
		Transactions:       execution.Transactions,
		Succeeded:          execution.Succeeded,
		Failed:             execution.Failed,
		DryRun:             execution.DryRun,
		Result:             execution.Result,
		Signature:          execution.Signature,
		TxID:               execution.TxID,
		Slot:               execution.Slot,
		Fee:                execution.Fee,
		ExplorerURL:        execution.ExplorerURL,
		VerificationStatus: execution.VerificationStatus,
	}
}