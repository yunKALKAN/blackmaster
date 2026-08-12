package proposal

import (
	"fmt"
)

// Validator Proposal validator'ı
type Validator struct{}

// NewValidator yeni bir Proposal validator'ı oluşturur
func NewValidator() *Validator {
	return &Validator{}
}

// Validate Proposal'ı doğrular
func (v *Validator) Validate(proposal *Proposal) error {
	// Proposal ID kontrolü
	if proposal.ProposalID == "" {
		return fmt.Errorf("proposal ID boş olamaz")
	}

	// Source Plan ID kontrolü
	if proposal.SourcePlanID == "" {
		return fmt.Errorf("source plan ID boş olamaz")
	}

	// Payment count kontrolü
	if proposal.PaymentCount == 0 {
		return fmt.Errorf("proposal en az bir ödeme içermelidir")
	}

	// Network kontrolü
	if proposal.Network == "" {
		return fmt.Errorf("network boş olamaz")
	}

	// Treasury wallet kontrolü
	if proposal.TreasuryWallet == "" {
		return fmt.Errorf("treasury wallet boş olamaz")
	}

	// Validation durumunu güncelle
	proposal.Validation = "PASS"
	proposal.Ready = true

	return nil
}
