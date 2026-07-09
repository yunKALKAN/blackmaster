package treasury

import "time"

// Wallet Treasury wallet yapısı
type Wallet struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Address     string    `json:"address"`
	Role        string    `json:"role"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	Enabled     bool      `json:"enabled"`
}

// Vault Treasury vault yapısı
type Vault struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Asset       string    `json:"asset"`
	Balance     float64   `json:"balance"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	Enabled     bool      `json:"enabled"`
}

// Policy Treasury politikası
type Policy struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	Enabled     bool      `json:"enabled"`
}

// TreasuryStatus Treasury durumu
type TreasuryStatus struct {
	WalletCount  int       `json:"wallet_count"`
	VaultCount   int       `json:"vault_count"`
	PolicyCount  int       `json:"policy_count"`
	Assets       string    `json:"assets"`
	Health       string    `json:"health"`
	Mode         string    `json:"mode"`
	LastUpdated  time.Time `json:"last_updated"`
}