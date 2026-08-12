package treasury

import (
	"fmt"
	"time"
)

// Service Treasury servisi
type Service struct {
	registry *Registry
}

// NewService yeni bir Treasury servisi oluşturur
func NewService() *Service {
	return &Service{
		registry: NewRegistry(),
	}
}

// GetStatus Treasury durumunu döndürür
func (s *Service) GetStatus() *TreasuryStatus {
	return &TreasuryStatus{
		WalletCount: s.registry.GetWalletCount(),
		VaultCount:  s.registry.GetVaultCount(),
		PolicyCount: s.registry.GetPolicyCount(),
		Assets:      "Mock",
		Health:      "GREEN",
		Mode:        "MVP",
		LastUpdated: time.Now(),
	}
}

// GetWallets tüm wallet'ları döndürür
func (s *Service) GetWallets() []*Wallet {
	return s.registry.GetWallets()
}

// GetVaults tüm vault'ları döndürür
func (s *Service) GetVaults() []*Vault {
	return s.registry.GetVaults()
}

// GetPolicies tüm politikaları döndürür
func (s *Service) GetPolicies() []*Policy {
	return s.registry.GetPolicies()
}

// Initialize Treasury'yi başlatır
func (s *Service) Initialize() error {
	manifest := GetDomainManifest()
	descriptor := GetRuntimeDescriptor()

	fmt.Printf("Treasury Domain Başlatılıyor...\n")
	fmt.Printf("Domain: %s v%s\n", manifest.DomainName, manifest.DomainVersion)
	fmt.Printf("Runtime: %s\n", descriptor.RuntimeID)
	fmt.Printf("Status: %s\n", descriptor.Status)

	return nil
}
