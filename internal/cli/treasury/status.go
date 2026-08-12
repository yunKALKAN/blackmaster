package treasury

import (
	"fmt"

	"github.com/mucize/mios/internal/treasury"
)

// StatusCommand treasury status komutunu temsil eder
type StatusCommand struct {
	service *treasury.Service
}

// NewStatusCommand yeni bir treasury status komutu oluşturur
func NewStatusCommand(service *treasury.Service) *StatusCommand {
	return &StatusCommand{
		service: service,
	}
}

// Execute komutu çalıştırır
func (c *StatusCommand) Execute() error {
	// Treasury servisini başlat
	if err := c.service.Initialize(); err != nil {
		return fmt.Errorf("treasury başlatma hatası: %w", err)
	}

	fmt.Println()
	fmt.Println("BLACKMASTER")
	fmt.Println()
	fmt.Println("Product      : MIOS v0.3.0")
	fmt.Println("Architecture : v3.2")
	fmt.Println("Environment  : DEVNET")
	fmt.Println()
	fmt.Println("--------------------------------")
	fmt.Println()

	// Treasury durumunu al
	status := c.service.GetStatus()

	fmt.Println("Treasury")
	fmt.Println()
	fmt.Printf("Wallet Count : %d\n", status.WalletCount)
	fmt.Printf("Vault Count  : %d\n", status.VaultCount)
	fmt.Printf("Policies     : %d\n", status.PolicyCount)
	fmt.Printf("Assets       : %s\n", status.Assets)
	fmt.Printf("Health       : %s\n", status.Health)
	fmt.Println()
	fmt.Printf("Mode          : %s\n", status.Mode)
	fmt.Println()

	return nil
}
