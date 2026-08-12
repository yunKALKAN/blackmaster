package payment

import "time"

// DomainManifest Payment domain manifest'i
type DomainManifest struct {
	DomainName    string    `json:"domain_name"`
	DomainVersion string    `json:"domain_version"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Dependencies  []string  `json:"dependencies"`
	Capabilities  []string  `json:"capabilities"`
	Status        string    `json:"status"`
}

// GetDomainManifest Payment domain manifest'ini döndürür
func GetDomainManifest() *DomainManifest {
	return &DomainManifest{
		DomainName:    "payment",
		DomainVersion: "1.0.0",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		Dependencies:  []string{"treasury", "wallet", "blockchain"},
		Capabilities:  []string{"payment_plan", "payment_builder", "payment_validation", "payment_execution"},
		Status:        "ACTIVE",
	}
}
