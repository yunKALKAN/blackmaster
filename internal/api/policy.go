package api

import (
	"fmt"
	"os"
	"strconv"
)

// PolicyAuthorizer validates a withdrawal request against configured policy rules.
type PolicyAuthorizer struct {
	maxAmount float64
}

// NewPolicyAuthorizer creates a new policy authorizer from environment.
func NewPolicyAuthorizer() *PolicyAuthorizer {
	max := 0.01 // default 0.01 SOL hard cap on devnet
	if raw := os.Getenv("MIOS_POLICY_MAX_AMOUNT"); raw != "" {
		if v, err := strconv.ParseFloat(raw, 64); err == nil && v > 0 {
			max = v
		}
	}
	return &PolicyAuthorizer{maxAmount: max}
}

// Authorize checks that the request is allowed before execution.
func (p *PolicyAuthorizer) Authorize(req PaymentRequest) error {
	if req.Destination == "" {
		return fmt.Errorf("policy: destination required")
	}
	if req.Amount <= 0 {
		return fmt.Errorf("policy: amount must be positive")
	}
	if req.Amount > p.maxAmount {
		return fmt.Errorf("policy: amount %.9f exceeds maximum %.9f", req.Amount, p.maxAmount)
	}
	return nil
}
