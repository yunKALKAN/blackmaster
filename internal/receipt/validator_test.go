package receipt

import (
	"testing"
	"time"
)

func TestValidator_Validate_Success(t *testing.T) {
	// Given
	validator := NewValidator()
	receipt := &Receipt{
		ReceiptID:    "RCPT-000001",
		ProposalID:   "PROP-000001",
		PlanID:       "PLAN-000001",
		CreatedAt:    time.Now(),
		Result:       "SUCCESS",
		Transactions: 12,
		Succeeded:    12,
		Failed:       0,
		Version:      "1.0.0",
		Mode:         "RECEIPT",
	}

	// When
	err := validator.Validate(receipt)

	// Then
	if err != nil {
		t.Fatalf("Validation başarısız: %v", err)
	}
}

func TestValidator_Validate_EmptyReceiptID(t *testing.T) {
	// Given
	validator := NewValidator()
	receipt := &Receipt{
		ReceiptID:    "",
		ProposalID:   "PROP-000001",
		PlanID:       "PLAN-000001",
		Transactions: 12,
		Succeeded:    12,
		Failed:       0,
		Result:       "SUCCESS",
	}

	// When
	err := validator.Validate(receipt)

	// Then
	if err == nil {
		t.Error("Empty ReceiptID hatası bekleniyordu")
	}
	if err.Error() != "receipt ID boş olamaz" {
		t.Errorf("Beklenen hata mesajı: 'receipt ID boş olamaz', alınan: '%s'", err.Error())
	}
}

func TestValidator_Validate_EmptyProposalID(t *testing.T) {
	// Given
	validator := NewValidator()
	receipt := &Receipt{
		ReceiptID:    "RCPT-000001",
		ProposalID:   "",
		PlanID:       "PLAN-000001",
		Transactions: 12,
		Succeeded:    12,
		Failed:       0,
		Result:       "SUCCESS",
	}

	// When
	err := validator.Validate(receipt)

	// Then
	if err == nil {
		t.Error("Empty ProposalID hatası bekleniyordu")
	}
}

func TestValidator_Validate_EmptyPlanID(t *testing.T) {
	// Given
	validator := NewValidator()
	receipt := &Receipt{
		ReceiptID:    "RCPT-000001",
		ProposalID:   "PROP-000001",
		PlanID:       "",
		Transactions: 12,
		Succeeded:    12,
		Failed:       0,
		Result:       "SUCCESS",
	}

	// When
	err := validator.Validate(receipt)

	// Then
	if err == nil {
		t.Error("Empty PlanID hatası bekleniyordu")
	}
}

func TestValidator_Validate_ZeroTransactions(t *testing.T) {
	// Given
	validator := NewValidator()
	receipt := &Receipt{
		ReceiptID:    "RCPT-000001",
		ProposalID:   "PROP-000001",
		PlanID:       "PLAN-000001",
		Transactions: 0,
		Succeeded:    0,
		Failed:       0,
		Result:       "SUCCESS",
	}

	// When
	err := validator.Validate(receipt)

	// Then
	if err == nil {
		t.Error("Zero transactions hatası bekleniyordu")
	}
}

func TestValidator_Validate_TransactionsLessThanSucceededPlusFailed(t *testing.T) {
	// Given
	validator := NewValidator()
	receipt := &Receipt{
		ReceiptID:    "RCPT-000001",
		ProposalID:   "PROP-000001",
		PlanID:       "PLAN-000001",
		Transactions: 5,
		Succeeded:    4,
		Failed:       2, // 4 + 2 = 6 > 5
		Result:       "SUCCESS",
	}

	// When
	err := validator.Validate(receipt)

	// Then
	if err == nil {
		t.Error("Transactions < Succeeded + Failed hatası bekleniyordu")
	}
}

func TestValidator_Validate_InvalidResult(t *testing.T) {
	// Given
	validator := NewValidator()
	receipt := &Receipt{
		ReceiptID:    "RCPT-000001",
		ProposalID:   "PROP-000001",
		PlanID:       "PLAN-000001",
		Transactions: 12,
		Succeeded:    12,
		Failed:       0,
		Result:       "INVALID",
	}

	// When
	err := validator.Validate(receipt)

	// Then
	if err == nil {
		t.Error("Invalid result hatası bekleniyordu")
	}
}