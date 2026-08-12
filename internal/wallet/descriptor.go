package wallet

import "time"

// Descriptor Wallet Registry runtime descriptor'ını temsil eder
type Descriptor struct {
	State           string
	Healthy         bool
	StartedAt       time.Time
	LastHealthCheck time.Time
}

// GetDescriptor Wallet Registry descriptor'ını döner
func GetDescriptor() *Descriptor {
	return &Descriptor{
		State:           "RUNNING",
		Healthy:         true,
		StartedAt:       time.Now(),
		LastHealthCheck: time.Now(),
	}
}
