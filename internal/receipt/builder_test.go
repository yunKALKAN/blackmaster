package receipt

import (
	"testing"
)

func TestNewReceipt(t *testing.T) {
	// Given
	receiptID := "RCPT-000001"
	proposalID := "PROP-000001"
	planID := "PLAN-000001"
	transactions := 12
	succeeded := 12
	failed := 0

	// When
	receipt := NewReceipt(receiptID, proposalID, planID, transactions, succeeded, failed)
	receipt.Result = "SUCCESS" // Builder'da hesaplanacak

	// Then
	if receipt.ReceiptID != receiptID {
		t.Errorf("Beklenen ReceiptID: %s, alınan: %s", receiptID, receipt.ReceiptID)
	}
	if receipt.ProposalID != proposalID {
		t.Errorf("Beklenen ProposalID: %s, alınan: %s", proposalID, receipt.ProposalID)
	}
	if receipt.PlanID != planID {
		t.Errorf("Beklenen PlanID: %s, alınan: %s", planID, receipt.PlanID)
	}
	if receipt.Result != "SUCCESS" {
		t.Errorf("Beklenen Result: %s, alınan: %s", "SUCCESS", receipt.Result)
	}
	if receipt.Transactions != transactions {
		t.Errorf("Beklenen Transactions: %d, alınan: %d", transactions, receipt.Transactions)
	}
	if receipt.Succeeded != succeeded {
		t.Errorf("Beklenen Succeeded: %d, alınan: %d", succeeded, receipt.Succeeded)
	}
	if receipt.Failed != failed {
		t.Errorf("Beklenen Failed: %d, alınan: %d", failed, receipt.Failed)
	}
	if receipt.Version != "1.0.0" {
		t.Errorf("Beklenen Version: 1.0.0, alınan: %s", receipt.Version)
	}
	if receipt.Mode != "RECEIPT" {
		t.Errorf("Beklenen Mode: RECEIPT, alınan: %s", receipt.Mode)
	}
}

func TestBuilder_Build_Pending(t *testing.T) {
	// Given
	builder := NewBuilder()
	proposalID := "PROP-000001"
	planID := "PLAN-000001"
	txCount := 12
	succeeded := 12

	// When
	receipt, err := builder.Build(proposalID, planID, txCount, succeeded)

	// Then
	if err != nil {
		t.Fatalf("Build başarısız: %v", err)
	}
	if receipt.ReceiptID == "" {
		t.Error("ReceiptID boş olamaz")
	}
	if receipt.ProposalID != proposalID {
		t.Errorf("Beklenen ProposalID: %s, alınan: %s", proposalID, receipt.ProposalID)
	}
	if receipt.PlanID != planID {
		t.Errorf("Beklenen PlanID: %s, alınan: %s", planID, receipt.PlanID)
	}
	if receipt.Transactions != txCount {
		t.Errorf("Beklenen Transactions: %d, alınan: %d", txCount, receipt.Transactions)
	}
	if receipt.Succeeded != succeeded {
		t.Errorf("Beklenen Succeeded: %d, alınan: %d", succeeded, receipt.Succeeded)
	}
	if receipt.Failed != 0 {
		t.Errorf("Beklenen Failed: 0, alınan: %d", receipt.Failed)
	}
	if receipt.Result != "PENDING" {
		t.Errorf("Beklenen Result: PENDING, alınan: %s", receipt.Result)
	}
	if receipt.VerificationStatus != "PENDING" {
		t.Errorf("Beklenen VerificationStatus: PENDING, alınan: %s", receipt.VerificationStatus)
	}
}

func TestBuilder_Build_PartialFailure(t *testing.T) {
	// Given
	builder := NewBuilder()
	proposalID := "PROP-000002"
	planID := "PLAN-000002"
	txCount := 10
	succeeded := 8

	// When
	receipt, err := builder.Build(proposalID, planID, txCount, succeeded)

	// Then
	if err != nil {
		t.Fatalf("Build başarısız: %v", err)
	}
	if receipt.Failed != 2 {
		t.Errorf("Beklenen Failed: 2, alınan: %d", receipt.Failed)
	}
	if receipt.Result != "FAILED" {
		t.Errorf("Beklenen Result: FAILED, alınan: %s", receipt.Result)
	}
}
