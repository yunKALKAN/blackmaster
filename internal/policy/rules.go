package policy

// MultiSigPolicy çok imzalı politika
type MultiSigPolicy struct{}

func (p *MultiSigPolicy) Name() string {
	return "MultiSig"
}

func (p *MultiSigPolicy) Enabled() bool {
	return true
}

func (p *MultiSigPolicy) Evaluate(request *TransferRequest) *PolicyResult {
	// Basit MultiSig kontrolü - production'da gerçek imza kontrolü yapılmalı
	if request.Amount > 1000 {
		return &PolicyResult{
			PolicyName: p.Name(),
			Status:     "FAIL",
			Message:    "1000 üzeri işlemler Multi-Sig gerektirir",
			Details: map[string]interface{}{
				"amount":    request.Amount,
				"threshold": 1000,
			},
		}
	}

	return &PolicyResult{
		PolicyName: p.Name(),
		Status:     "PASS",
		Message:    "Multi-Sig kontrolü geçti",
		Details: map[string]interface{}{
			"amount": request.Amount,
		},
	}
}

// DailyLimitPolicy günlük limit politikası
type DailyLimitPolicy struct {
	dailyLimit float64
	dailyUsed  float64
}

func NewDailyLimitPolicy(limit float64) *DailyLimitPolicy {
	return &DailyLimitPolicy{
		dailyLimit: limit,
		dailyUsed:  0,
	}
}

func (p *DailyLimitPolicy) Name() string {
	return "DailyLimit"
}

func (p *DailyLimitPolicy) Enabled() bool {
	return true
}

func (p *DailyLimitPolicy) Evaluate(request *TransferRequest) *PolicyResult {
	if p.dailyUsed+request.Amount > p.dailyLimit {
		return &PolicyResult{
			PolicyName: p.Name(),
			Status:     "FAIL",
			Message:    "Günlük limit aşıldı",
			Details: map[string]interface{}{
				"daily_limit": p.dailyLimit,
				"daily_used":  p.dailyUsed,
				"requested":   request.Amount,
			},
		}
	}

	return &PolicyResult{
		PolicyName: p.Name(),
		Status:     "PASS",
		Message:    "Günlük limit kontrolü geçti",
		Details: map[string]interface{}{
			"daily_limit": p.dailyLimit,
			"daily_used":  p.dailyUsed,
		},
	}
}

// MaxTransferPolicy maksimum transfer politikası
type MaxTransferPolicy struct {
	maxTransfer float64
}

func NewMaxTransferPolicy(max float64) *MaxTransferPolicy {
	return &MaxTransferPolicy{
		maxTransfer: max,
	}
}

func (p *MaxTransferPolicy) Name() string {
	return "MaxTransfer"
}

func (p *MaxTransferPolicy) Enabled() bool {
	return true
}

func (p *MaxTransferPolicy) Evaluate(request *TransferRequest) *PolicyResult {
	if request.Amount > p.maxTransfer {
		return &PolicyResult{
			PolicyName: p.Name(),
			Status:     "FAIL",
			Message:    "Maksimum transfer limiti aşıldı",
			Details: map[string]interface{}{
				"max_transfer": p.maxTransfer,
				"requested":    request.Amount,
			},
		}
	}

	return &PolicyResult{
		PolicyName: p.Name(),
		Status:     "PASS",
		Message:    "Maksimum transfer kontrolü geçti",
		Details: map[string]interface{}{
			"max_transfer": p.maxTransfer,
			"requested":    request.Amount,
		},
	}
}

// TreasuryReservePolicy treasury rezerv politikası
type TreasuryReservePolicy struct {
	minReserve     float64
	currentBalance float64
}

func NewTreasuryReservePolicy(minReserve, currentBalance float64) *TreasuryReservePolicy {
	return &TreasuryReservePolicy{
		minReserve:     minReserve,
		currentBalance: currentBalance,
	}
}

func (p *TreasuryReservePolicy) Name() string {
	return "TreasuryReserve"
}

func (p *TreasuryReservePolicy) Enabled() bool {
	return true
}

func (p *TreasuryReservePolicy) Evaluate(request *TransferRequest) *PolicyResult {
	if p.currentBalance-request.Amount < p.minReserve {
		return &PolicyResult{
			PolicyName: p.Name(),
			Status:     "FAIL",
			Message:    "Treasury rezerv limiti altına düşülemez",
			Details: map[string]interface{}{
				"min_reserve":     p.minReserve,
				"current_balance": p.currentBalance,
				"requested":       request.Amount,
				"remaining":       p.currentBalance - request.Amount,
			},
		}
	}

	return &PolicyResult{
		PolicyName: p.Name(),
		Status:     "PASS",
		Message:    "Treasury rezerv kontrolü geçti",
		Details: map[string]interface{}{
			"min_reserve":     p.minReserve,
			"current_balance": p.currentBalance,
			"remaining":       p.currentBalance - request.Amount,
		},
	}
}
