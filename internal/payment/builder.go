package payment

import (
	"fmt"
)

// Builder Payment builder
type Builder struct {
	planGenerator *PaymentPlanGenerator
	validator     *Validator
}

// NewBuilder yeni bir Payment builder oluşturur
func NewBuilder() *Builder {
	return &Builder{
		planGenerator: NewPaymentPlanGenerator(),
		validator:     NewValidator(),
	}
}

// Build yeni bir Payment planı oluşturur ve doğrular
func (b *Builder) Build() (*PaymentPlan, error) {
	// Plan oluştur
	plan, err := b.planGenerator.GeneratePlan()
	if err != nil {
		return nil, fmt.Errorf("plan oluşturma hatası: %w", err)
	}

	// Doğrula
	if err := b.validator.ValidatePlan(plan); err != nil {
		return nil, fmt.Errorf("plan doğrulama hatası: %w", err)
	}

	return plan, nil
}
