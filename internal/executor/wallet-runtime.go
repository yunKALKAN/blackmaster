package executor

import (
	"fmt"

	"github.com/mucize/mios/internal/blockchain"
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
	wr := &WalletRuntime{
		WalletID:    "MIOS_DEVNET_TREASURY",
		Network:     "devnet",
		Chain:       "solana",
		Balance:     0,
		LastChecked: "",
	}
	_ = wr.Load()
	return wr
}

// Load cüzdanı yükler ve public key'i signer'dan türetir
func (wr *WalletRuntime) Load() error {
	signer, err := blockchain.NewSigner()
	if err != nil {
		wr.Ready = false
		wr.PublicKey = ""
		return err
	}

	wr.PublicKey = signer.PublicKey().String()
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
