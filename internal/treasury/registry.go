package treasury

import (
	"time"
)

// Registry Treasury registry'si
type Registry struct {
	wallets  []*Wallet
	vaults   []*Vault
	policies []*Policy
}

// NewRegistry yeni bir Treasury registry oluşturur
func NewRegistry() *Registry {
	registry := &Registry{
		wallets:  make([]*Wallet, 0),
		vaults:   make([]*Vault, 0),
		policies: make([]*Policy, 0),
	}

	// MVP için örnek veriler ekliyoruz
	registry.initSampleData()

	return registry
}

// initSampleData MVP için örnek verileri başlatır
func (r *Registry) initSampleData() {
	// Örnek Wallet'lar
	r.wallets = append(r.wallets, &Wallet{
		ID:        "wallet-001",
		Name:      "HAZINE_MERKEZ",
		Address:   "HazineMerkezWalletAddress",
		Role:      "TREASURY",
		Status:    "ENABLED",
		CreatedAt: time.Now(),
		Enabled:   true,
	})

	r.wallets = append(r.wallets, &Wallet{
		ID:        "wallet-002",
		Name:      "OPERASYONEL",
		Address:   "OperasyonelWalletAddress",
		Role:      "OPERATIONAL",
		Status:    "ENABLED",
		CreatedAt: time.Now(),
		Enabled:   true,
	})

	r.wallets = append(r.wallets, &Wallet{
		ID:        "wallet-003",
		Name:      "YEDek",
		Address:   "YedekWalletAddress",
		Role:      "BACKUP",
		Status:    "ENABLED",
		CreatedAt: time.Now(),
		Enabled:   true,
	})

	// Örnek Vault
	r.vaults = append(r.vaults, &Vault{
		ID:        "vault-001",
		Name:      "MAIN_VAULT",
		Asset:     "SOL",
		Balance:   1000000.0,
		Status:    "ENABLED",
		CreatedAt: time.Now(),
		Enabled:   true,
	})

	// Örnek Politikalar
	r.policies = append(r.policies, &Policy{
		ID:          "policy-001",
		Name:        "MULTI_SIG_POLICY",
		Description: "Tüm işlemler multi-sig ile onaylanmalı",
		Status:      "ACTIVE",
		CreatedAt:   time.Now(),
		Enabled:     true,
	})

	r.policies = append(r.policies, &Policy{
		ID:          "policy-002",
		Name:        "DAILY_LIMIT_POLICY",
		Description: "Günlük işlem limiti kontrolü",
		Status:      "ACTIVE",
		CreatedAt:   time.Now(),
		Enabled:     true,
	})
}

// GetWalletCount wallet sayısını döndürür
func (r *Registry) GetWalletCount() int {
	return len(r.wallets)
}

// GetVaultCount vault sayısını döndürür
func (r *Registry) GetVaultCount() int {
	return len(r.vaults)
}

// GetPolicyCount politika sayısını döndürür
func (r *Registry) GetPolicyCount() int {
	return len(r.policies)
}

// GetWallets tüm wallet'ları döndürür
func (r *Registry) GetWallets() []*Wallet {
	return r.wallets
}

// GetByID ID'ye göre wallet getirir
func (r *Registry) GetByID(id string) (*Wallet, bool) {
	for _, wallet := range r.wallets {
		if wallet.ID == id {
			return wallet, true
		}
	}
	return nil, false
}

// GetVaults tüm vault'ları döndürür
func (r *Registry) GetVaults() []*Vault {
	return r.vaults
}

// GetPolicies tüm politikaları döndürür
func (r *Registry) GetPolicies() []*Policy {
	return r.policies
}
