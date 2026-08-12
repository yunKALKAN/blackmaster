package proposal

import "time"

// DomainManifest Proposal domain manifest'i
type DomainManifest struct {
	DomainName    string    `json:"domain_name"`
	DomainVersion string    `json:"domain_version"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Dependencies  []string  `json:"dependencies"`
	Capabilities  []string  `json:"capabilities"`
	Status        string    `json:"status"`
}

// GetDomainManifest Proposal domain manifest'ini döndürür
func GetDomainManifest() *DomainManifest {
	return &DomainManifest{
		DomainName:    "proposal",
		DomainVersion: "1.0.0",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
		Dependencies:  []string{"payment", "treasury", "wallet"},
		Capabilities:  []string{"proposal_builder", "proposal_validator", "proposal_serializer", "proposal_execution"},
		Status:        "ACTIVE",
	}
}
