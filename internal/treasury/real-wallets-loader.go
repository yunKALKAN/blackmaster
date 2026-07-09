package treasury

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// LoadRealWallets gerçek Ethereum cüzdanlarını yükler
func LoadRealWallets() (*Registry, error) {
	// Gerçek cüzdan dosyasını oku
	realWalletsPath := "internal/treasury/real-wallets.json"
	data, err := os.ReadFile(realWalletsPath)
	if err != nil {
		return nil, fmt.Errorf("gerçek cüzdan dosyası okunamadı: %w", err)
	}

	var realWallets struct {
		Version    string `json:"version"`
		Chain      string `json:"chain"`
		Network    string `json:"network"`
		Wallets    []struct {
			ID           string   `json:"id"`
			Name         string   `json:"name"`
			Address      string   `json:"address"`
			Role         string   `json:"role"`
			Status       string   `json:"status"`
			BalanceTRY   float64  `json:"balance_try"`
			Permissions  []string `json:"permissions"`
		} `json:"wallets"`
	}

	if err := json.Unmarshal(data, &realWallets); err != nil {
		return nil, fmt.Errorf("gerçek cüzdan JSON parse hatası: %w", err)
	}

	// Yeni registry oluştur
	registry := &Registry{
		wallets:  make([]*Wallet, 0),
		vaults:   make([]*Vault, 0),
		policies: make([]*Policy, 0),
	}

	// Gerçek cüzdanları ekle
	for _, rw := range realWallets.Wallets {
		status := "ENABLED"
		if rw.Status != "" {
			status = rw.Status
		}

		wallet := &Wallet{
			ID:        rw.ID,
			Name:      rw.Name,
			Address:   rw.Address,
			Role:      rw.Role,
			Status:    status,
			CreatedAt: time.Now(),
			Enabled:   true,
		}

		registry.wallets = append(registry.wallets, wallet)
	}

	// MAIN_VAULT oluştur (en yüksek bakiyeli cüzdan)
	mainVault := &Vault{
		ID:        "MAIN_VAULT",
		Name:      "MAIN_VAULT",
		Asset:     "ETH",
		Balance:   0.0, // Gerçek bakiye Ethereum'da
		Status:    "ENABLED",
		CreatedAt: time.Now(),
		Enabled:   true,
	}
	registry.vaults = append(registry.vaults, mainVault)

	// Multi-Sig politikası ekle (Blockchain Güvenlik Protokolleri)
	multiSigPolicy := &Policy{
		ID:          "MULTI_SIG_POLICY",
		Name:        "Multi-Sig Policy",
		Description: "Kritik imzalar Multi-Sig ile yapılır (AJAN_1_Core)",
		Status:      "ACTIVE",
		CreatedAt:   time.Now(),
		Enabled:     true,
	}
	registry.policies = append(registry.policies, multiSigPolicy)

	// 2-Stage Approval politikası ekle
	twoStagePolicy := &Policy{
		ID:          "TWO_STAGE_APPROVAL",
		Name:        "2-Stage Approval",
		Description: "Her önemli eylem iki aşamalı onaydan geçer (AJAN_1_Core)",
		Status:      "ACTIVE",
		CreatedAt:   time.Now(),
		Enabled:     true,
	}
	registry.policies = append(registry.policies, twoStagePolicy)

	return registry, nil
}

// GetRealWalletSummary gerçek cüzdan özetini döndürür
func GetRealWalletSummary() (map[string]interface{}, error) {
	registry, err := LoadRealWallets()
	if err != nil {
		return nil, err
	}

	summary := map[string]interface{}{
		"total_wallets":    registry.GetWalletCount(),
		"total_vaults":     registry.GetVaultCount(),
		"total_policies":   registry.GetPolicyCount(),
		"chain":            "ethereum",
		"network":          "mainnet",
		"security_level":   "MULTI_SIG + 2STAGE_APPROVAL",
		"loaded_at":        time.Now(),
	}

	return summary, nil
}