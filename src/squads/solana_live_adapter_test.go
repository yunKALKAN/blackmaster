package squads

import "testing"

func TestSolanaLiveAdapterCreate(t *testing.T) {

	adapter := NewSolanaLiveAdapter(
		"https://api.mainnet-beta.solana.com",
	)

	if adapter.RPCURL == "" {
		t.Fatal("missing rpc url")
	}
}
