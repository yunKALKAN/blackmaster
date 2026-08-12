package policy

// Engine politika motoru
type Engine struct {
	policies []Policy
}

// NewEngine yeni bir politika motoru oluşturur
func NewEngine() *Engine {
	engine := &Engine{
		policies: make([]Policy, 0),
	}

	// İlk 4 kuralı ekle
	engine.AddPolicy(&MultiSigPolicy{})
	engine.AddPolicy(NewDailyLimitPolicy(10000))            // Günlük 10000 limit
	engine.AddPolicy(NewMaxTransferPolicy(5000))            // Maksimum 5000 transfer
	engine.AddPolicy(NewTreasuryReservePolicy(1000, 10000)) // Minimum 1000 rezerv, mevcut 10000

	return engine
}

// AddPolicy politika ekler
func (e *Engine) AddPolicy(policy Policy) {
	e.policies = append(e.policies, policy)
}

// Evaluate tüm politikaları değerlendirir
func (e *Engine) Evaluate(request *TransferRequest) []*PolicyResult {
	results := make([]*PolicyResult, 0)

	for _, policy := range e.policies {
		if !policy.Enabled() {
			continue
		}

		result := policy.Evaluate(request)
		results = append(results, result)
	}

	return results
}

// EvaluateOverall genel sonucu değerlendirir
func (e *Engine) EvaluateOverall(request *TransferRequest) string {
	results := e.Evaluate(request)

	for _, result := range results {
		if result.Status == "FAIL" {
			return "FAIL"
		}
	}

	return "PASS"
}
