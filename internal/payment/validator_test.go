package payment

import (
	"math"
	"testing"
)

func TestValidateProposal_Success(t *testing.T) {
	// Given
	proposal := &Proposal{
		ProposalID:   "PROP-000001",
		Source:       "HazineMerkezWalletAddress",
		Amount:       1000.0,
		Signer:       "SignerWalletAddress",
		Threshold:    2,
		NonceAccount: "NonceAccountAddress",
	}

	// When
	err := ValidateProposal(proposal)

	// Then
	if err != nil {
		t.Fatalf("ValidateProposal başarısız: %v", err)
	}
}

func TestValidateProposal_EmptySource(t *testing.T) {
	// Given
	proposal := &Proposal{
		ProposalID:   "PROP-000002",
		Source:       "",
		Amount:       1000.0,
		Signer:       "SignerWalletAddress",
		Threshold:    2,
		NonceAccount: "NonceAccountAddress",
	}

	// When
	err := ValidateProposal(proposal)

	// Then
	if err == nil {
		t.Error("Beklenen hata: source boş olamaz")
	}
}

func TestValidateProposal_ZeroAmount(t *testing.T) {
	// Given
	proposal := &Proposal{
		ProposalID:   "PROP-000003",
		Source:       "HazineMerkezWalletAddress",
		Amount:       0,
		Signer:       "SignerWalletAddress",
		Threshold:    2,
		NonceAccount: "NonceAccountAddress",
	}

	// When
	err := ValidateProposal(proposal)

	// Then
	if err == nil {
		t.Error("Beklenen hata: tutar pozitif olmalıdır")
	}
}

func TestValidateProposal_EmptySigner(t *testing.T) {
	// Given
	proposal := &Proposal{
		ProposalID:   "PROP-000004",
		Source:       "HazineMerkezWalletAddress",
		Amount:       1000.0,
		Signer:       "",
		Threshold:    2,
		NonceAccount: "NonceAccountAddress",
	}

	// When
	err := ValidateProposal(proposal)

	// Then
	if err == nil {
		t.Error("Beklenen hata: signer boş olamaz")
	}
}

func TestValidateProposal_ZeroThreshold(t *testing.T) {
	// Given
	proposal := &Proposal{
		ProposalID:   "PROP-000005",
		Source:       "HazineMerkezWalletAddress",
		Amount:       1000.0,
		Signer:       "SignerWalletAddress",
		Threshold:    0,
		NonceAccount: "NonceAccountAddress",
	}

	// When
	err := ValidateProposal(proposal)

	// Then
	if err == nil {
		t.Error("Beklenen hata: threshold pozitif olmalıdır")
	}
}

func TestValidateProposal_EmptyNonceAccount(t *testing.T) {
	// Given
	proposal := &Proposal{
		ProposalID:   "PROP-000006",
		Source:       "HazineMerkezWalletAddress",
		Amount:       1000.0,
		Signer:       "SignerWalletAddress",
		Threshold:    2,
		NonceAccount: "",
	}

	// When
	err := ValidateProposal(proposal)

	// Then
	if err == nil {
		t.Error("Beklenen hata: nonce account boş olamaz")
	}
}

func TestValidatePlan_Valid(t *testing.T) {
	validator := NewValidator()
	plan := &PaymentPlan{
		PlanID:         "PLAN-000001",
		TreasuryWallet: "EAACX7cN3PUWtsYPiRAMM1itr54v2pdvj3ADni2vJceu",
		TotalAmount:    0.001,
		PaymentCount:   1,
		Payments: []*Payment{
			{
				ID:        "PAY-001",
				Recipient: "9xQeWvG816bUx9EPjHmaT23yvJ2RwJ5h9565BCoJdN1",
				Amount:    0.001,
				Asset:     "SOL",
			},
		},
	}

	if err := validator.ValidatePlan(plan); err != nil {
		t.Fatalf("valid plan rejected: %v", err)
	}
}

func TestValidatePlan_EmptyRecipient(t *testing.T) {
	validator := NewValidator()
	plan := &PaymentPlan{
		PlanID:         "PLAN-000002",
		TreasuryWallet: "EAACX7cN3PUWtsYPiRAMM1itr54v2pdvj3ADni2vJceu",
		TotalAmount:    0.001,
		PaymentCount:   1,
		Payments: []*Payment{
			{
				ID:        "PAY-001",
				Recipient: "",
				Amount:    0.001,
				Asset:     "SOL",
			},
		},
	}

	if err := validator.ValidatePlan(plan); err == nil {
		t.Error("expected error for empty recipient")
	}
}

func TestValidatePlan_ZeroAmount(t *testing.T) {
	validator := NewValidator()
	plan := &PaymentPlan{
		PlanID:         "PLAN-000003",
		TreasuryWallet: "EAACX7cN3PUWtsYPiRAMM1itr54v2pdvj3ADni2vJceu",
		TotalAmount:    0,
		PaymentCount:   1,
		Payments: []*Payment{
			{
				ID:        "PAY-001",
				Recipient: "9xQeWvG816bUx9EPjHmaT23yvJ2RwJ5h9565BCoJdN1",
				Amount:    0,
				Asset:     "SOL",
			},
		},
	}

	if err := validator.ValidatePlan(plan); err == nil {
		t.Error("expected error for zero amount")
	}
}

func TestValidatePlan_NaNAmount(t *testing.T) {
	validator := NewValidator()
	plan := &PaymentPlan{
		PlanID:         "PLAN-000004",
		TreasuryWallet: "EAACX7cN3PUWtsYPiRAMM1itr54v2pdvj3ADni2vJceu",
		TotalAmount:    math.NaN(),
		PaymentCount:   1,
		Payments: []*Payment{
			{
				ID:        "PAY-001",
				Recipient: "9xQeWvG816bUx9EPjHmaT23yvJ2RwJ5h9565BCoJdN1",
				Amount:    math.NaN(),
				Asset:     "SOL",
			},
		},
	}

	if err := validator.ValidatePlan(plan); err == nil {
		t.Error("expected error for NaN amount")
	}
}
