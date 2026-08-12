package executor

import (
	"fmt"
	"time"
)

// Audit Ledger kaydı
type Audit struct {
	AuditID     string    `json:"audit_id"`
	ProposalID  string    `json:"proposal_id"`
	ExecutionID string    `json:"execution_id"`
	ReceiptHash string    `json:"receipt_hash"`
	Signature   string    `json:"signature"`
	TxID        string    `json:"tx_id"`
	Slot        uint64    `json:"slot"`
	Network     string    `json:"network"`
	Destination string    `json:"destination"`
	Amount      float64   `json:"amount"`
	CFELID      string    `json:"cfel_id"`
	Timestamp   time.Time `json:"timestamp"`
	Status      string    `json:"status"`
}

// AuditLedger Audit defteri
type AuditLedger struct {
	audits []Audit
}

// NewAuditLedger yeni bir Audit defteri oluşturur
func NewAuditLedger() *AuditLedger {
	return &AuditLedger{
		audits: make([]Audit, 0),
	}
}

// Record Audit kaydı oluşturur
func (al *AuditLedger) Record(proposalID, executionID, receiptHash string, status string) *Audit {
	audit := &Audit{
		AuditID:     generateAuditID(),
		ProposalID:  proposalID,
		ExecutionID: executionID,
		ReceiptHash: receiptHash,
		Timestamp:   time.Now(),
		Status:      status,
	}

	al.audits = append(al.audits, *audit)
	return audit
}

// RecordFromExecution Execution'den Audit kaydı oluşturur
func (al *AuditLedger) RecordFromExecution(execution *Execution, receiptHash string) *Audit {
	audit := &Audit{
		AuditID:     generateAuditID(),
		ProposalID:  execution.ProposalID,
		ExecutionID: execution.ExecutionID,
		ReceiptHash: receiptHash,
		Signature:   execution.Signature,
		TxID:        execution.TxID,
		Slot:        execution.Slot,
		Network:     execution.Network,
		Destination: execution.Destination,
		Amount:      execution.Amount,
		CFELID:      execution.CFELID,
		Timestamp:   time.Now(),
		Status:      execution.Result,
	}

	al.audits = append(al.audits, *audit)
	return audit
}

// RecordFromExecutionReport ExecutionReport'ten Audit kaydı oluşturur
func (al *AuditLedger) RecordFromExecutionReport(report *ExecutionReport, receiptID string) *Audit {
	audit := &Audit{
		AuditID:     generateAuditID(),
		ProposalID:  report.ProposalID,
		ExecutionID: report.ExecutionID,
		ReceiptHash: generateReceiptHash(receiptID),
		Signature:   report.Signature,
		TxID:        report.TxID,
		Slot:        report.Slot,
		Network:     report.Network,
		Destination: report.Destination,
		Amount:      report.Amount,
		CFELID:      report.CFELID,
		Timestamp:   time.Now(),
		Status:      report.Result,
	}

	al.audits = append(al.audits, *audit)
	return audit
}

// GetAudits tüm audit kayıtlarını döndürür
func (al *AuditLedger) GetAudits() []Audit {
	return al.audits
}

// generateAuditID audit ID'si üretir
func generateAuditID() string {
	return fmt.Sprintf("AUDIT-%d", time.Now().UnixNano())
}

// generateReceiptHash Receipt hash'i üretir
func generateReceiptHash(receiptID string) string {
	return fmt.Sprintf("HASH-%s", receiptID)
}
