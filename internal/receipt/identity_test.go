package receipt

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/mucize/mios/internal/executor"
)

// A. Sequential uniqueness: 1000 receipts, all IDs unique.
func TestReceiptID_SequentialUniqueness(t *testing.T) {
	builder := NewBuilder()
	seen := make(map[string]struct{})

	for i := 0; i < 1000; i++ {
		receipt, err := builder.Build(fmt.Sprintf("PROP-%06d", i), "PLAN-000001", 1, 1)
		if err != nil {
			t.Fatalf("build failed: %v", err)
		}
		if receipt.ReceiptID == "" {
			t.Fatalf("receipt id empty at iteration %d", i)
		}
		if _, ok := seen[receipt.ReceiptID]; ok {
			t.Fatalf("duplicate receipt id: %s", receipt.ReceiptID)
		}
		seen[receipt.ReceiptID] = struct{}{}
	}

	if len(seen) != 1000 {
		t.Fatalf("expected 1000 unique ids, got %d", len(seen))
	}
}

// B. Concurrent uniqueness: receipts generated concurrently, all IDs unique.
func TestReceiptID_ConcurrentUniqueness(t *testing.T) {
	builder := NewBuilder()
	var mu sync.Mutex
	seen := make(map[string]struct{})
	var wg sync.WaitGroup

	const workers = 100
	const perWorker = 100

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				receipt, err := builder.Build(fmt.Sprintf("PROP-W%02d-%04d", w, j), "PLAN-000001", 1, 1)
				if err != nil {
					t.Errorf("build failed: %v", err)
					return
				}
				mu.Lock()
				if _, ok := seen[receipt.ReceiptID]; ok {
					t.Errorf("duplicate receipt id: %s", receipt.ReceiptID)
				}
				seen[receipt.ReceiptID] = struct{}{}
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()

	if len(seen) != workers*perWorker {
		t.Fatalf("expected %d unique ids, got %d", workers*perWorker, len(seen))
	}
}

// C. Restart persistence: a new builder after many generations still produces unique IDs.
func TestReceiptID_RestartPersistence(t *testing.T) {
	first := NewBuilder()
	firstID, err := first.Build("PROP-000001", "PLAN-000001", 1, 1)
	if err != nil {
		t.Fatalf("first build failed: %v", err)
	}

	// Simulate a new process by creating a new builder.
	second := NewBuilder()
	secondID, err := second.Build("PROP-000002", "PLAN-000001", 1, 1)
	if err != nil {
		t.Fatalf("second build failed: %v", err)
	}

	if firstID.ReceiptID == secondID.ReceiptID {
		t.Fatalf("receipt ids collided after restart: %s", firstID.ReceiptID)
	}

	if !strings.HasPrefix(firstID.ReceiptID, "RCPT-") || !strings.HasPrefix(secondID.ReceiptID, "RCPT-") {
		t.Fatalf("receipt id does not use RCPT- prefix: %s / %s", firstID.ReceiptID, secondID.ReceiptID)
	}
}

// F. Different transactions produce different receipt IDs.
func TestReceiptID_DifferentExecutionDifferentReceipt(t *testing.T) {
	builder := NewBuilder()

	exec1 := &executor.Execution{
		ExecutionID:        "EXEC-1",
		ProposalID:         "PROP-1",
		PlanID:             "PLAN-1",
		Result:             "SUCCESS",
		VerificationStatus: "VERIFIED",
		Signature:          "SIG1",
		TxID:               "TX1",
		Slot:               100,
		CFELID:             "CFEL-1",
		Transactions:       1,
		Succeeded:          1,
		Failed:             0,
	}
	exec2 := &executor.Execution{
		ExecutionID:        "EXEC-2",
		ProposalID:         "PROP-2",
		PlanID:             "PLAN-2",
		Result:             "SUCCESS",
		VerificationStatus: "VERIFIED",
		Signature:          "SIG2",
		TxID:               "TX2",
		Slot:               200,
		CFELID:             "CFEL-2",
		Transactions:       1,
		Succeeded:          1,
		Failed:             0,
	}

	r1, err := builder.BuildFromExecution(exec1)
	if err != nil {
		t.Fatalf("build1 failed: %v", err)
	}
	r2, err := builder.BuildFromExecution(exec2)
	if err != nil {
		t.Fatalf("build2 failed: %v", err)
	}

	if r1.ReceiptID == r2.ReceiptID {
		t.Fatalf("different executions produced the same receipt id: %s", r1.ReceiptID)
	}

	if r1.TxID != "TX1" || r2.TxID != "TX2" {
		t.Fatalf("receipt txid not preserved")
	}
}

// E. Same execution retry must NOT produce a second successful receipt with same correlation.
func TestReceiptID_SameExecutionRetryUniqueReceipt(t *testing.T) {
	builder := NewBuilder()

	exec := &executor.Execution{
		ExecutionID:        "EXEC-SAME",
		ProposalID:         "PROP-SAME",
		PlanID:             "PLAN-SAME",
		Result:             "SUCCESS",
		VerificationStatus: "VERIFIED",
		Signature:          "SIG-SAME",
		TxID:               "TX-SAME",
		Slot:               300,
		CFELID:             "CFEL-SAME",
		Transactions:       1,
		Succeeded:          1,
		Failed:             0,
	}

	r1, err := builder.BuildFromExecution(exec)
	if err != nil {
		t.Fatalf("build1 failed: %v", err)
	}
	r2, err := builder.BuildFromExecution(exec)
	if err != nil {
		t.Fatalf("build2 failed: %v", err)
	}

	if r1.ReceiptID == r2.ReceiptID {
		t.Fatalf("retry produced duplicate receipt id: %s", r1.ReceiptID)
	}

	// Both must still reference the same on-chain signature/slot.
	if r1.Signature != r2.Signature || r1.Slot != r2.Slot {
		t.Fatalf("retry did not preserve on-chain authority")
	}
}

// G. Audit correlation: each receipt is referenced one-to-one by an audit record.
func TestReceipt_AuditCorrelation(t *testing.T) {
	builder := NewBuilder()
	ledger := executor.NewAuditLedger()

	exec := &executor.Execution{
		ExecutionID:        "EXEC-AUDIT",
		ProposalID:         "PROP-AUDIT",
		PlanID:             "PLAN-AUDIT",
		Result:             "SUCCESS",
		VerificationStatus: "VERIFIED",
		Signature:          "SIG-AUDIT",
		TxID:               "TX-AUDIT",
		Slot:               400,
		CFELID:             "CFEL-AUDIT",
		Transactions:       1,
		Succeeded:          1,
		Failed:             0,
	}

	receipt, err := builder.BuildFromExecution(exec)
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}

	audit := ledger.RecordFromExecution(exec, receipt.ReceiptID)
	if audit.ReceiptID != receipt.ReceiptID {
		t.Fatalf("audit receipt id mismatch: got %s, want %s", audit.ReceiptID, receipt.ReceiptID)
	}
	if audit.AuditID == "" {
		t.Fatalf("audit id empty")
	}

	// Receipt can store its audit id if the caller updates it.
	receipt.AuditID = audit.AuditID
	if receipt.AuditID != audit.AuditID {
		t.Fatalf("receipt audit id not set")
	}
}

// H. CFEL correlation: receipt preserves CFEL → signature → slot chain.
func TestReceipt_CFELCorrelation(t *testing.T) {
	builder := NewBuilder()

	exec := &executor.Execution{
		ExecutionID:        "EXEC-CFEL",
		ProposalID:         "PROP-CFEL",
		PlanID:             "PLAN-CFEL",
		Result:             "SUCCESS",
		VerificationStatus: "VERIFIED",
		Signature:          "SIG-CFEL",
		TxID:               "TX-CFEL",
		Slot:               500,
		CFELID:             "CFEL-CFEL-123",
		Transactions:       1,
		Succeeded:          1,
		Failed:             0,
	}

	receipt, err := builder.BuildFromExecution(exec)
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}

	if receipt.CFELID != exec.CFELID {
		t.Fatalf("receipt CFEL id mismatch: got %s, want %s", receipt.CFELID, exec.CFELID)
	}
	if receipt.Signature != exec.Signature {
		t.Fatalf("receipt signature mismatch")
	}
	if receipt.Slot != exec.Slot {
		t.Fatalf("receipt slot mismatch")
	}
	if receipt.ProposalID != exec.ProposalID {
		t.Fatalf("receipt proposal id mismatch")
	}
	if receipt.PlanID != exec.PlanID {
		t.Fatalf("receipt plan id mismatch")
	}
	if receipt.ExecutionID != exec.ExecutionID {
		t.Fatalf("receipt execution id mismatch")
	}
}
