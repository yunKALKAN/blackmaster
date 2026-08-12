package policy

// Policy politika arayüzü
type Policy interface {
	// Evaluate politikayı değerlendirir
	Evaluate(request *TransferRequest) *PolicyResult

	// Name politika adını döndürür
	Name() string

	// Enabled politika aktif mi
	Enabled() bool
}

// TransferRequest transfer isteği
type TransferRequest struct {
	Amount     float64 `json:"amount"`
	Asset      string  `json:"asset"`
	FromWallet string  `json:"from_wallet"`
	ToWallet   string  `json:"to_wallet"`
	Actor      string  `json:"actor"`
	Timestamp  string  `json:"timestamp"`
}

// PolicyResult politika sonucu
type PolicyResult struct {
	PolicyName string                 `json:"policy_name"`
	Status     string                 `json:"status"` // PASS, FAIL, WARNING
	Message    string                 `json:"message"`
	Details    map[string]interface{} `json:"details"`
}
