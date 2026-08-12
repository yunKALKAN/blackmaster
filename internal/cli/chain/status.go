package chain

import (
	"context"
	"fmt"

	"github.com/mucize/mios/internal/blockchain"
	"github.com/mucize/mios/internal/config"
)

// StatusCommand chain status komutunu temsil eder
type StatusCommand struct {
	client *blockchain.Client
}

// NewStatusCommand yeni bir chain status komutu oluşturur
func NewStatusCommand(client *blockchain.Client) *StatusCommand {
	return &StatusCommand{
		client: client,
	}
}

// Execute komutu çalıştırır
func (c *StatusCommand) Execute() error {
	ctx := context.Background()

	fmt.Println("BLACKMASTER")
	fmt.Println()
	fmt.Printf("Product      : MIOS v0.2.0\n")
	fmt.Printf("Architecture : v3.2\n")
	fmt.Printf("Environment  : %s\n", config.GetNetwork())
	fmt.Println()
	fmt.Println("--------------------------------")
	fmt.Println()

	// Blockchain durumunu al
	status, err := c.client.Status(ctx)
	if err != nil {
		return fmt.Errorf("chain status alınamadı: %w", err)
	}

	fmt.Printf("Chain         : %s\n", c.client.Name())
	fmt.Printf("RPC           : %s\n", config.GetRPCURL())
	fmt.Printf("Client        : %s\n", status.NodeVersion)
	fmt.Printf("Genesis Hash  : %s\n", status.GenesisHash)
	fmt.Printf("Current Slot  : %d\n", status.Slot)
	fmt.Printf("Block Height  : %d\n", status.BlockHeight)
	fmt.Printf("Latency       : %s\n", status.Latency)
	fmt.Printf("Health        : GREEN\n")
	fmt.Println()

	return nil
}
