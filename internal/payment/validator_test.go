package payment

import (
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