package executor

import (
	"fmt"
	"time"
)

// Audit Ledger kaydı
type Audit struct {
	AuditID      string    `json:"audit_id"`
	ProposalID   string    `json:"proposal_id"`
	ExecutionID  string    `json:"execution_id"`
	ReceiptHash  string    `json:"receipt_hash"`
	Timestamp    time.Time `json:"timestamp"`
	Status       string    `json:"status"`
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
func (al *AuditLedger) Record(proposalID, executionID, receiptHash string) *Audit {
	audit := &Audit{
		AuditID:     generateAuditID(),
		ProposalID:  proposalID,
		ExecutionID: executionID,
		ReceiptHash: receiptHash,
		Timestamp:   time.Now(),
		Status:      "SUCCESS",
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
		Timestamp:   time.Now(),
		Status:      execution.Result,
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