package wallet

// WalletStatus cüzdan yaşam durumlarını temsil eder
type WalletStatus string

const (
	WalletStatusEnabled  WalletStatus = "ENABLED"
	WalletStatusDisabled WalletStatus = "DISABLED"
	WalletStatusFrozen   WalletStatus = "FROZEN"
	WalletStatusArchived WalletStatus = "ARCHIVED"
)

// WalletRole cüzdan rolünü temsil eder
type WalletRole string

const (
	WalletRoleTreasury WalletRole = "TREASURY"
	WalletRolePayment  WalletRole = "PAYMENT"
	WalletRoleNFT      WalletRole = "NFT"
	WalletRoleImport   WalletRole = "IMPORT"
)

// Permission cüzdan izinlerini temsil eder
type Permission string

const (
	PermissionRead     Permission = "READ"
	PermissionProposal Permission = "PROPOSAL"
	PermissionExecute  Permission = "EXECUTE"
)

// Wallet cüzdan yapısını temsil eder
type Wallet struct {
	ID          string
	Name        string
	Address     string
	Status      WalletStatus
	Chain       string
	Role        WalletRole
	Permissions []Permission
}

// WalletRegistry cüzdan kayıt defterini temsil eder
type WalletRegistry struct {
	wallets []Wallet
}

// NewWalletRegistry yeni bir cüzdan kayıt defteri oluşturur
func NewWalletRegistry() *WalletRegistry {
	return &WalletRegistry{
		wallets: []Wallet{
			{
				ID:          "HAZINE_MERKEZ_BANKASI",
				Name:        "HAZINE_MERKEZ_BANKASI",
				Address:     "9xQeWvG816bUx9EPjHmaT23yvJ2RwJ5h9565BCoJdN1", // Örnek adres
				Status:      WalletStatusEnabled,
				Chain:       "Solana",
				Role:        WalletRoleTreasury,
				Permissions: []Permission{PermissionRead, PermissionProposal, PermissionExecute},
			},
			{
				ID:          "REZERV_ATM",
				Name:        "REZERV_ATM",
				Address:     "7xKpBg4j8vNvBh2s5vG9pL3mK2jH5i9oN3qR4tY7uW1", // Örnek adres
				Status:      WalletStatusEnabled,
				Chain:       "Solana",
				Role:        WalletRoleImport,
				Permissions: []Permission{PermissionRead, PermissionProposal},
			},
			{
				ID:          "MUCIZE_MAKBUZ_NFT",
				Name:        "MUCIZE_MAKBUZ_NFT",
				Address:     "5yRfDj7k9oNwBh3s6vG8pL4mK3jH6i0oN4qR5tY8vW2", // Örnek adres
				Status:      WalletStatusEnabled,
				Chain:       "Solana",
				Role:        WalletRoleNFT,
				Permissions: []Permission{PermissionRead},
			},
		},
	}
}

// ListAll tüm cüzdanları listeler
func (r *WalletRegistry) ListAll() []Wallet {
	return r.wallets
}

// GetByID ID'ye göre cüzdan getirir
func (r *WalletRegistry) GetByID(id string) (*Wallet, bool) {
	for _, wallet := range r.wallets {
		if wallet.ID == id {
			return &wallet, true
		}
	}
	return nil, false
}
