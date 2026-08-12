package squads

import (
	"testing"
)

func TestPrepareTransaction(t *testing.T) {

	msg := BuildMessageV0(
		"8JD3xUruQ1WwjCLyBQqRbCtLZNQgX4RFg9EhYwXZKhrB",
		"BLOCKHASH_TEST_001",
		[][]byte{
			[]byte("instruction_1"),
		},
	)

	adapter := NewSolanaAdapter(
		"https://api.mainnet-beta.solana.com",
	)

	if adapter == nil {
		t.Fatal("adapter creation failed")
	}

	tx := PrepareTransaction(msg)

	if tx.Status != "READY_FOR_SERIALIZE" {
		t.Fatal("transaction preparation failed")
	}

	if tx.FeePayer == "" {
		t.Fatal("missing fee payer")
	}

	if tx.Blockhash == "" {
		t.Fatal("missing blockhash")
	}

}
