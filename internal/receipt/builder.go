package receipt

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/mucize/mios/internal/executor"
)

// Builder Receipt builder interface'i
type Builder interface {
	Build(proposalID, planID string, txCount, succeeded int) (*Receipt, error)
}

type receiptBuilder struct{}

var receiptCounter uint64

// NewBuilder yeni bir Builder oluşturur
func NewBuilder() Builder {
	return &receiptBuilder{}
}

// NewReceiptBuilder yeni bir Receipt oluşturucu oluşturur (geri uyumluluk için)
func NewReceiptBuilder() *ReceiptBuilder {
	return &ReceiptBuilder{}
}

// ReceiptBuilder Receipt oluşturucu (geri uyumluluk için)
type ReceiptBuilder struct{}

// NewReceipt factory fonksiyonu - Receipt oluşturma mantığı tek noktada
func NewReceipt(receiptID, proposalID, planID string, transactions, succeeded, failed int) *Receipt {
	return &Receipt{
		ReceiptID:    receiptID,
		ProposalID:   proposalID,
		PlanID:       planID,
		CreatedAt:    time.Now(),
		Result:       "", // Builder'da hesaplanacak
		Transactions: transactions,
		Succeeded:    succeeded,
		Failed:       failed,
		Version:      "1.0.0",
		Mode:         "RECEIPT",
	}
}

// nextReceiptID benzersiz receipt ID üretir (atomic)
func nextReceiptID() string {
	n := atomic.AddUint64(&receiptCounter, 1)
	return fmt.Sprintf("RCPT-%06d", n)
}

// Build Receipt oluşturur
func (b *receiptBuilder) Build(proposalID, planID string, txCount, succeeded int) (*Receipt, error) {
	failed := txCount - succeeded
	if failed < 0 {
		failed = 0
	}

	result := "SUCCESS"
	if failed > 0 {
		result = "FAILED"
	}

	id := nextReceiptID()
	receipt := NewReceipt(id, proposalID, planID, txCount, succeeded, failed)
	receipt.Result = result

	// Sprint 31.3 - Validator hook aktif
	validator := NewValidator()
	if err := validator.Validate(receipt); err != nil {
		return nil, fmt.Errorf("validation hatası: %w", err)
	}

	return receipt, nil
}

// BuildFromExecution Execution'den Receipt oluşturur
func (b *receiptBuilder) BuildFromExecution(execution *executor.Execution) (*Receipt, error) {
	receipt := NewReceipt(nextReceiptID(), execution.ProposalID, execution.PlanID, 
		execution.Transactions, execution.Succeeded, execution.Failed)
	receipt.Result = execution.Result
	receipt.Signature = execution.Signature
	receipt.Slot = execution.Slot
	receipt.Fee = execution.Fee
	receipt.ExplorerURL = execution.ExplorerURL
	receipt.VerificationStatus = execution.VerificationStatus
	
	// Sprint 31.3 - Validator hook aktif
	validator := NewValidator()
	if err := validator.Validate(receipt); err != nil {
		return nil, fmt.Errorf("validation hatası: %w", err)
	}
	
	return receipt, nil
}

// Build Receipt oluşturur (geri uyumluluk için)
func (b *ReceiptBuilder) Build(proposalID, planID string, txCount, succeeded int) (*Receipt, error) {
	builder := NewBuilder()
	return builder.Build(proposalID, planID, txCount, succeeded)
}

// BuildFromExecutionReport ExecutionReport'ten Receipt oluşturur (geri uyumluluk için)
func (b *ReceiptBuilder) BuildFromExecutionReport(report *executor.ExecutionReport) (*Receipt, error) {
	return b.Build(report.ProposalID, report.PlanID, report.Transactions, report.Succeeded)
}