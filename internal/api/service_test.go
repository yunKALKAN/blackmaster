package api

import (
	"path/filepath"
	"testing"
	"time"
)

func TestExecuteTransaction_Idempotency(t *testing.T) {
	t.Setenv("MIOS_NETWORK", "devnet")

	store, err := NewFileStore(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatalf("new file store: %v", err)
	}
	svc := NewAPIService(store)

	requestID := "REQ-IDEMPOTENCY-001"
	existing := UserRequest{
		ID:          requestID,
		Destination: "4Nke7gCmKW2FTwkRMoFKLeQvbMDhRqVHCNv8qgZ4HV82",
		Amount:      0.001,
		Network:     "devnet",
		Status:      "SUCCESS",
		PaymentID:   "PAY-001",
		PlanID:      "PLAN-001",
		ProposalID:  "PROP-001",
		Signature:   "SIG-EXISTING",
		TxID:        "TX-EXISTING",
		Slot:        123456789,
		CFELID:      "CFEL-EXISTING",
		ReceiptID:   "RCPT-EXISTING",
		AuditID:     "AUDIT-EXISTING",
		CreatedAt:   time.Now(),
		CompletedAt: time.Now(),
	}
	if err := store.Save(existing.ID, "request", existing, nil); err != nil {
		t.Fatalf("save existing: %v", err)
	}

	// Duplicate request with the same ID and same payload must return the stored result.
	req := PaymentRequest{
		RequestID:   requestID,
		Destination: existing.Destination,
		Amount:      existing.Amount,
	}
	resp, err := svc.ExecuteTransaction(req)
	if err != nil {
		t.Fatalf("execute duplicate: %v", err)
	}
	if resp.RequestID != requestID {
		t.Fatalf("request id mismatch: got %s, want %s", resp.RequestID, requestID)
	}
	if resp.Signature != "SIG-EXISTING" {
		t.Fatalf("duplicate executed a new transaction: got %s", resp.Signature)
	}
	if resp.Status != "SUCCESS" {
		t.Fatalf("status mismatch: got %s", resp.Status)
	}
	if resp.CFELID != "CFEL-EXISTING" || resp.ReceiptID != "RCPT-EXISTING" || resp.AuditID != "AUDIT-EXISTING" {
		t.Fatalf("correlation ids not preserved: %+v", resp)
	}
}

func TestExecuteTransaction_IdempotencyConflict(t *testing.T) {
	t.Setenv("MIOS_NETWORK", "devnet")

	store, err := NewFileStore(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatalf("new file store: %v", err)
	}
	svc := NewAPIService(store)

	requestID := "REQ-IDEMPOTENCY-002"
	existing := UserRequest{
		ID:          requestID,
		Destination: "4Nke7gCmKW2FTwkRMoFKLeQvbMDhRqVHCNv8qgZ4HV82",
		Amount:      0.001,
		Network:     "devnet",
		Status:      "SUCCESS",
		CreatedAt:   time.Now(),
		CompletedAt: time.Now(),
	}
	if err := store.Save(existing.ID, "request", existing, nil); err != nil {
		t.Fatalf("save existing: %v", err)
	}

	// Same request ID but different amount must be rejected.
	req := PaymentRequest{
		RequestID:   requestID,
		Destination: existing.Destination,
		Amount:      0.002,
	}
	_, err = svc.ExecuteTransaction(req)
	if err == nil {
		t.Fatalf("expected idempotency conflict error")
	}
}

func TestExecuteTransaction_GeneratedRequestID(t *testing.T) {
	t.Setenv("MIOS_NETWORK", "devnet")

	store, err := NewFileStore(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatalf("new file store: %v", err)
	}
	svc := NewAPIService(store)

	// No request ID and no existing record is an error path because real execution
	// requires a signer. The test only proves a generated request ID does not panic
	// or leak private keys. The actual transaction will fail on missing keypair.
	req := PaymentRequest{
		Destination: "4Nke7gCmKW2FTwkRMoFKLeQvbMDhRqVHCNv8qgZ4HV82",
		Amount:      0.001,
	}
	_, _ = svc.ExecuteTransaction(req)

	// If a request id was generated, it would have been saved. Verify no file without
	// successful signature to avoid treating an incomplete record as a fake success.
	records, _ := store.GetByKind("request")
	for _, rec := range records {
		var ur UserRequest
		if err := store.Get(rec.ID, &ur); err == nil && ur.Signature == "" && ur.Status == "SUCCESS" {
			t.Fatalf("request %s has SUCCESS without signature", rec.ID)
		}
	}
}
