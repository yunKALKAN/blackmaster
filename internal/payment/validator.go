package payment

import (
	"fmt"
)

// Validator Payment validator'ı
type Validator struct{}

// NewValidator yeni bir Payment validator'ı oluşturur
func NewValidator() *Validator {
	return &Validator{}
}

// ValidatePlan Payment planını doğrular
func (v *Validator) ValidatePlan(plan *PaymentPlan) error {
	// Plan ID kontrolü
	if plan.PlanID == "" {
		return fmt.Errorf("plan ID boş olamaz")
	}

	// Ödeme sayısı kontrolü
	if plan.PaymentCount == 0 {
		return fmt.Errorf("plan en az bir ödeme içermelidir")
	}

	// Toplam tutar kontrolü
	if plan.TotalAmount <= 0 {
		return fmt.Errorf("toplam tutar pozitif olmalıdır")
	}

	// Network kontrolü
	if plan.Network == "" {
		return fmt.Errorf("network boş olamaz")
	}

	// Treasury wallet kontrolü
	if plan.TreasuryWallet == "" {
		return fmt.Errorf("treasury wallet boş olamaz")
	}

	// Ödeme doğrulaması
	for _, payment := range plan.Payments {
		if err := v.ValidatePayment(payment); err != nil {
			return fmt.Errorf("ödeme doğrulama hatası (%s): %w", payment.ID, err)
		}
	}

	// Validation durumunu güncelle
	plan.Validation = "PASS"

	return nil
}

// ValidatePayment Payment'ı doğrular
func (v *Validator) ValidatePayment(payment *Payment) error {
	if payment.ID == "" {
		return fmt.Errorf("payment ID boş olamaz")
	}

	if payment.Recipient == "" {
		return fmt.Errorf("recipient boş olamaz")
	}

	if payment.Amount <= 0 {
		return fmt.Errorf("tutar pozitif olmalıdır")
	}

	if payment.Asset == "" {
		return fmt.Errorf("asset boş olamaz")
	}

	return nil
}

// ValidateProposal Proposal'ı doğrular
func ValidateProposal(p *Proposal) error {
	if err := validateBalance(p.Source, p.Amount); err != nil {
		return err
	}
	if err := validateAuthority(p.Signer, p.Threshold); err != nil {
		return err
	}
	if err := validateNonce(p.NonceAccount); err != nil {
		return err
	}
	return nil
}

// validateBalance Bakiye doğrulaması
func validateBalance(source string, amount float64) error {
	if source == "" {
		return fmt.Errorf("source boş olamaz")
	}
	if amount <= 0 {
		return fmt.Errorf("tutar pozitif olmalıdır")
	}
	return nil
}

// validateAuthority Yetki doğrulaması
func validateAuthority(signer string, threshold int) error {
	if signer == "" {
		return fmt.Errorf("signer boş olamaz")
	}
	if threshold <= 0 {
		return fmt.Errorf("threshold pozitif olmalıdır")
	}
	return nil
}

// validateNonce Nonce doğrulaması
func validateNonce(nonceAccount string) error {
	if nonceAccount == "" {
		return fmt.Errorf("nonce account boş olamaz")
	}
	return nil
}