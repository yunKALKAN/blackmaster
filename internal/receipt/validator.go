package receipt

import (
	"fmt"
)

// Validator Receipt validator'ı
type Validator struct{}

// NewValidator yeni bir Receipt validator'ı oluşturur
func NewValidator() *Validator {
	return &Validator{}
}

// Validate Receipt'ı doğrular
func (v *Validator) Validate(receipt *Receipt) error {
	// Receipt ID kontrolü
	if receipt.ReceiptID == "" {
		return fmt.Errorf("receipt ID boş olamaz")
	}

	// Proposal ID kontrolü
	if receipt.ProposalID == "" {
		return fmt.Errorf("proposal ID boş olamaz")
	}

	// Plan ID kontrolü
	if receipt.PlanID == "" {
		return fmt.Errorf("plan ID boş olamaz")
	}

	// Transaction sayısı kontrolü
	if receipt.Transactions == 0 {
		return fmt.Errorf("transaction sayısı pozitif olmalıdır")
	}

	// Transactions ≥ Succeeded + Failed kontrolü
	if receipt.Transactions < (receipt.Succeeded + receipt.Failed) {
		return fmt.Errorf("transactions sayısı succeeded + failed'dan küçük olamaz")
	}

	// Result kontrolü
	if receipt.Result != "SUCCESS" && receipt.Result != "FAILED" && receipt.Result != "PENDING" {
		return fmt.Errorf("result yalnızca SUCCESS, FAILED veya PENDING olabilir")
	}

	// SUCCESS requires real verified on-chain evidence
	if receipt.Result == "SUCCESS" {
		if receipt.VerificationStatus != "VERIFIED" {
			return fmt.Errorf("SUCCESS receipt requires VERIFIED status")
		}
		if receipt.Signature == "" {
			return fmt.Errorf("SUCCESS receipt requires a signature")
		}
		if receipt.TxID == "" {
			return fmt.Errorf("SUCCESS receipt requires a txid")
		}
		if receipt.Slot == 0 {
			return fmt.Errorf("SUCCESS receipt requires a slot")
		}
		if receipt.CFELID == "" {
			return fmt.Errorf("SUCCESS receipt requires a CFEL ID")
		}
	}

	return nil
}
