package treasury

import "time"

// DomainManifest Treasury domain manifest'i
type DomainManifest struct {
	DomainName    string    `json:"domain_name"`
	DomainVersion string    `json:"domain_version"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Dependencies  []string  `json:"dependencies"`
	Capabilities  []string  `json:"capabilities"`
	Status        string    `json:"status"`
}

// GetDomainManifest Treasury domain manifest'ini döndürür
func GetDomainManifest() *DomainManifest {
	return &DomainManifest{
		DomainName:    "treasury",
		DomainVersion: "1.0.0",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		Dependencies:  []string{"wallet", "blockchain"},
		Capabilities:  []string{"wallet_management", "vault_management", "policy_management", "asset_tracking"},
		Status:        "ACTIVE",
	}
}
