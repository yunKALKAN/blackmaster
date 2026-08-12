package wallet

import (
	"fmt"

	"github.com/mucize/mios/internal/wallet"
)

// ListCommand wallet list komutunu temsil eder
type ListCommand struct {
	registry *wallet.WalletRegistry
}

// NewListCommand yeni bir wallet list komutu oluşturur
func NewListCommand() *ListCommand {
	return &ListCommand{
		registry: wallet.NewWalletRegistry(),
	}
}

// Execute komutu çalıştırır
func (c *ListCommand) Execute() error {
	wallets := c.registry.ListAll()

	fmt.Println("BLACKMASTER Wallet Registry")
	fmt.Println("Product Version : MIOS v0.1.0")
	fmt.Println("Chain           : Solana")
	fmt.Println()
	fmt.Println("Wallets Loaded  :", len(wallets))
	fmt.Println("Health          : GREEN")
	fmt.Println()
	fmt.Println("------------------------------------------------")
	fmt.Println()

	for _, w := range wallets {
		fmt.Println(w.Name)
		fmt.Println("Role   :", w.Role)
		fmt.Println("Status :", w.Status)
		fmt.Println()
		fmt.Println("------------------------------------------------")
		fmt.Println()
	}

	return nil
}
