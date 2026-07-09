package executor

import (
	"fmt"
)

// WalletRuntime cüzdan çalışma zamanı durumu
type WalletRuntime struct {
	WalletID    string
	PublicKey   string
	Balance     float64
	Network     string
	Chain       string
	Ready       bool
	LastChecked string
}

// NewWalletRuntime yeni bir cüzdan çalışma zamanı oluşturur
func NewWalletRuntime() *WalletRuntime {
	return &WalletRuntime{
		WalletID:    "MIOS_DEVNET_TREASURY",
		PublicKey:   "EAACX7cN3PUWtsYPiRAMM1itr54v2pdvj3ADni2vJceu",
		Balance:     0.997412104,
		Network:     "devnet",
		Chain:       "solana",
		Ready:       false,
		LastChecked: "",
	}
}

// Load cüzdanı yükler
func (wr *WalletRuntime) Load() error {
	wr.Ready = true
	return nil
}

// GetPublicKey public key'i döndürür
func (wr *WalletRuntime) GetPublicKey() string {
	return wr.PublicKey
}

// GetBalance bakiyeyi döndürür
func (wr *WalletRuntime) GetBalance() float64 {
	return wr.Balance
}

// IsReady çalışma zamanı hazır mı
func (wr *WalletRuntime) IsReady() bool {
	return wr.Ready
}

// GetStatus durumu döndürür
func (wr *WalletRuntime) GetStatus() string {
	if wr.Ready {
		return "READY"
	}
	return "NOT_READY"
}

// String string temsilini döndürür
func (wr *WalletRuntime) String() string {
	return fmt.Sprintf("Wallet: %s | Balance: %.9f SOL | Status: %s", 
		wr.WalletID, wr.Balance, wr.GetStatus())
}