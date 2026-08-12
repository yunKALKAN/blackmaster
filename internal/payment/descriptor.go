package payment

import "time"

// RuntimeDescriptor Payment runtime descriptor'ı
type RuntimeDescriptor struct {
	DomainName  string    `json:"domain_name"`
	RuntimeID   string    `json:"runtime_id"`
	StartTime   time.Time `json:"start_time"`
	Status      string    `json:"status"`
	Health      string    `json:"health"`
	Version     string    `json:"version"`
	Environment string    `json:"environment"`
}

// GetRuntimeDescriptor Payment runtime descriptor'ını döndürür
func GetRuntimeDescriptor() *RuntimeDescriptor {
	return &RuntimeDescriptor{
		DomainName:  "payment",
		RuntimeID:   "payment-runtime-001",
		StartTime:   time.Now(),
		Status:      "RUNNING",
		Health:      "GREEN",
		Version:     "1.0.0",
		Environment: "DEVNET",
	}
}
