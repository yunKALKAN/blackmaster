package treasury

import "time"

// RuntimeState çalışma zamanı durumunu temsil eder
// Bu durum Configuration Registry'den türetilmiş (derived) veridir
type RuntimeState struct {
	GeneratedAt time.Time     `json:"generated_at"`
	Health      Health        `json:"health"`
	Wallets     []WalletState `json:"wallets"`
	Vaults      []VaultState  `json:"vaults"`
	Policies    []PolicyState `json:"policies"`
}

// Health çalışma zamanı sağlık durumu
type Health struct {
	Status           string    `json:"status"` // HEALTHY, WARNING, CRITICAL
	RPCStatus        string    `json:"rpc_status"`
	LastVerification time.Time `json:"last_verification"`
	VerificationPass bool      `json:"verification_pass"`
}

// WalletState cüzdan çalışma zamanı durumu
type WalletState struct {
	WalletID           string    `json:"wallet_id"`
	Address            string    `json:"address"`
	Balance            uint64    `json:"balance"`
	Nonce              uint64    `json:"nonce"`
	Health             string    `json:"health"`
	LastVerified       time.Time `json:"last_verified"`
	ConfirmationStatus string    `json:"confirmation_status"`
}

// VaultState vault çalışma zamanı durumu
type VaultState struct {
	VaultID          string    `json:"vault_id"`
	TotalBalance     uint64    `json:"total_balance"`
	AvailableBalance uint64    `json:"available_balance"`
	ReserveBalance   uint64    `json:"reserve_balance"`
	Health           string    `json:"health"`
	LastVerified     time.Time `json:"last_verified"`
}

// PolicyState politika çalışma zamanı durumu
type PolicyState struct {
	PolicyID        string    `json:"policy_id"`
	Status          string    `json:"status"` // ACTIVE, INACTIVE, WARNING
	LastEvaluated   time.Time `json:"last_evaluated"`
	EvaluationCount int       `json:"evaluation_count"`
	PassCount       int       `json:"pass_count"`
	FailCount       int       `json:"fail_count"`
}

// RuntimeSnapshot çalışma zamanı anlık görüntüsü
type RuntimeSnapshot struct {
	SnapshotID          string              `json:"snapshot_id"`
	Timestamp           time.Time           `json:"timestamp"`
	RuntimeState        RuntimeState        `json:"runtime_state"`
	VerificationSummary VerificationSummary `json:"verification_summary"`
}

// VerificationSummary doğrulama özeti
type VerificationSummary struct {
	TotalWallets    int    `json:"total_wallets"`
	VerifiedWallets int    `json:"verified_wallets"`
	FailedWallets   int    `json:"failed_wallets"`
	TotalVaults     int    `json:"total_vaults"`
	VerifiedVaults  int    `json:"verified_vaults"`
	FailedVaults    int    `json:"failed_vaults"`
	OverallStatus   string `json:"overall_status"`
}

// RuntimeService çalışma zamanı servisi
type RuntimeService struct {
	registry       *Registry
	eventPublisher *EventPublisher
	state          RuntimeState
	snapshots      []RuntimeSnapshot
}

// NewRuntimeService yeni bir çalışma zamanı servisi oluşturur
func NewRuntimeService(registry *Registry, eventPublisher *EventPublisher) *RuntimeService {
	return &RuntimeService{
		registry:       registry,
		eventPublisher: eventPublisher,
		snapshots:      make([]RuntimeSnapshot, 0),
	}
}

// UpdateState çalışma zamanı durumunu günceller
func (rs *RuntimeService) UpdateState() error {
	rs.state = RuntimeState{
		GeneratedAt: time.Now(),
		Health: Health{
			Status:           "HEALTHY",
			RPCStatus:        "CONNECTED",
			LastVerification: time.Now(),
			VerificationPass: true,
		},
		Wallets:  make([]WalletState, 0),
		Vaults:   make([]VaultState, 0),
		Policies: make([]PolicyState, 0),
	}

	// Wallet state güncelleme
	for _, wallet := range rs.registry.GetWallets() {
		walletState := WalletState{
			WalletID:           wallet.ID,
			Address:            wallet.Address,
			Balance:            0, // RPC'den çekilecek
			Nonce:              0, // RPC'den çekilecek
			Health:             "HEALTHY",
			LastVerified:       time.Now(),
			ConfirmationStatus: "CONFIRMED",
		}
		rs.state.Wallets = append(rs.state.Wallets, walletState)
	}

	// Vault state güncelleme
	for _, vault := range rs.registry.GetVaults() {
		vaultState := VaultState{
			VaultID:          vault.ID,
			TotalBalance:     uint64(vault.Balance),
			AvailableBalance: uint64(vault.Balance),
			ReserveBalance:   0,
			Health:           "HEALTHY",
			LastVerified:     time.Now(),
		}
		rs.state.Vaults = append(rs.state.Vaults, vaultState)
	}

	// Policy state güncelleme
	for _, policy := range rs.registry.GetPolicies() {
		policyState := PolicyState{
			PolicyID:        policy.ID,
			Status:          policy.Status,
			LastEvaluated:   time.Now(),
			EvaluationCount: 0,
			PassCount:       0,
			FailCount:       0,
		}
		rs.state.Policies = append(rs.state.Policies, policyState)
	}

	// Event yayınla
	rs.eventPublisher.Publish(EventTypeRuntimeUpdated, "RuntimeService", map[string]interface{}{
		"wallet_count": len(rs.state.Wallets),
		"vault_count":  len(rs.state.Vaults),
		"policy_count": len(rs.state.Policies),
	})

	return nil
}

// GetState çalışma zamanı durumunu döndürür
func (rs *RuntimeService) GetState() RuntimeState {
	return rs.state
}

// CreateSnapshot çalışma zamanı anlık görüntüsü oluşturur
func (rs *RuntimeService) CreateSnapshot() RuntimeSnapshot {
	snapshot := RuntimeSnapshot{
		SnapshotID:   "SNAP-" + time.Now().Format("20060102-150405"),
		Timestamp:    time.Now(),
		RuntimeState: rs.state,
		VerificationSummary: VerificationSummary{
			TotalWallets:    len(rs.state.Wallets),
			VerifiedWallets: len(rs.state.Wallets),
			FailedWallets:   0,
			TotalVaults:     len(rs.state.Vaults),
			VerifiedVaults:  len(rs.state.Vaults),
			FailedVaults:    0,
			OverallStatus:   "HEALTHY",
		},
	}

	rs.snapshots = append(rs.snapshots, snapshot)

	// Event yayınla
	rs.eventPublisher.Publish(EventTypeSnapshotCreated, "RuntimeService", map[string]interface{}{
		"snapshot_id": snapshot.SnapshotID,
		"timestamp":   snapshot.Timestamp,
	})

	return snapshot
}

// GetSnapshots tüm anlık görüntüleri döndürür
func (rs *RuntimeService) GetSnapshots() []RuntimeSnapshot {
	return rs.snapshots
}

// GetWalletState cüzdan durumunu döndürür
func (rs *RuntimeService) GetWalletState(walletID string) *WalletState {
	for _, wallet := range rs.state.Wallets {
		if wallet.WalletID == walletID {
			return &wallet
		}
	}
	return nil
}

// GetVaultState vault durumunu döndürür
func (rs *RuntimeService) GetVaultState(vaultID string) *VaultState {
	for _, vault := range rs.state.Vaults {
		if vault.VaultID == vaultID {
			return &vault
		}
	}
	return nil
}

// GetHealth sağlık durumunu döndürür
func (rs *RuntimeService) GetHealth() Health {
	return rs.state.Health
}
