package config

import (
	"fmt"
	"os"
	"strings"
)

// NetworkConfig is the single source of truth for Solana network/RPC settings.
type NetworkConfig struct {
	Network string
	RPCURL  string
	Chain   string
}

// GetNetwork returns the active Solana network from MIOS_NETWORK.
// Defaults to "devnet" only when not set. Mainnet is never the default.
func GetNetwork() string {
	if n := strings.TrimSpace(os.Getenv("MIOS_NETWORK")); n != "" {
		return n
	}
	return "devnet"
}

// GetRPCURL returns the Solana RPC endpoint.
// Defaults to public devnet only when not set.
func GetRPCURL() string {
	if u := strings.TrimSpace(os.Getenv("MIOS_RPC_URL")); u != "" {
		return u
	}
	network := GetNetwork()
	switch network {
	case "devnet":
		return "https://api.devnet.solana.com"
	case "mainnet", "mainnet-beta":
		return "https://api.mainnet-beta.solana.com"
	default:
		return "https://api.devnet.solana.com"
	}
}

// GetExplorerBaseURL returns the Solana Explorer base for the active network.
func GetExplorerBaseURL() string {
	network := GetNetwork()
	if network == "mainnet" || network == "mainnet-beta" {
		return "https://explorer.solana.com/tx/"
	}
	return "https://explorer.solana.com/tx/"
}

// GetExplorerTxURL returns the full explorer URL for a transaction.
func GetExplorerTxURL(signature string) string {
	base := GetExplorerBaseURL()
	url := base + signature
	if GetNetwork() == "devnet" {
		return url + "?cluster=devnet"
	}
	return url
}

// ValidateNetwork ensures the network is allowed and mainnet stays locked.
func ValidateNetwork() error {
	network := GetNetwork()
	switch network {
	case "devnet", "testnet":
		return nil
	case "mainnet", "mainnet-beta":
		return fmt.Errorf("mainnet is LOCKED: set MIOS_NETWORK=devnet")
	default:
		return fmt.Errorf("unsupported network %q: use devnet", network)
	}
}
