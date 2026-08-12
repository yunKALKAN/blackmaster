package payment

import (
	"fmt"
	"math"
	"strings"
)

type Validator struct{}

func NewValidator() *Validator {
	return &Validator{}
}

func (v *Validator) ValidatePlan(plan *PaymentPlan) error {

	if plan == nil {
		return fmt.Errorf("payment plan nil")
	}

	if strings.TrimSpace(plan.TreasuryWallet) == "" {
		return fmt.Errorf("treasury wallet boş olamaz")
	}

	if plan.TotalAmount <= 0 {
		return fmt.Errorf("total amount must be greater than zero")
	}

	if plan.PaymentCount <= 0 {
		return fmt.Errorf("payment count must be greater than zero")
	}

	if len(plan.Payments) == 0 {
		return fmt.Errorf("payments cannot be empty")
	}

	payment := plan.Payments[0]
	if strings.TrimSpace(payment.Recipient) == "" {
		return fmt.Errorf("payment recipient missing")
	}

	if payment.Amount <= 0 || math.IsNaN(payment.Amount) || math.IsInf(payment.Amount, 0) {
		return fmt.Errorf("payment amount must be a positive finite number")
	}

	if strings.ToUpper(payment.Asset) != "SOL" {
		return fmt.Errorf("unsupported asset: %s", payment.Asset)
	}

	return nil
}

func ValidateProposal(p *Proposal) error {

	if p == nil {
		return fmt.Errorf("proposal nil")
	}

	if strings.TrimSpace(p.Source) == "" {
		return fmt.Errorf("source boş olamaz")
	}

	if p.Amount <= 0 {
		return fmt.Errorf("amount must be greater than zero")
	}

	if strings.TrimSpace(p.Signer) == "" {
		return fmt.Errorf("signer boş olamaz")
	}

	if p.Threshold <= 0 {
		return fmt.Errorf("threshold pozitif olmalıdır")
	}

	if strings.TrimSpace(p.NonceAccount) == "" {
		return fmt.Errorf("nonce account boş olamaz")
	}

	return nil
}

func validateBalance(source string, amount float64) error {

	if strings.TrimSpace(source) == "" {
		return fmt.Errorf("source boş olamaz")
	}

	if amount <= 0 {
		return fmt.Errorf("amount must be greater than zero")
	}

	return nil
}
