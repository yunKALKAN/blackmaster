package squads

import "testing"

func TestRPCSenderRejectEmptyTransaction(t *testing.T) {

	sender := NewRPCSender(
		"https://api.mainnet-beta.solana.com",
	)

	_, err := sender.Send([]byte{})

	if err == nil {
		t.Fatal("expected empty transaction error")
	}
}

func TestRPCSenderReady(t *testing.T) {

	sender := NewRPCSender(
		"https://api.mainnet-beta.solana.com",
	)

	result, err := sender.Send(
		[]byte{1, 2, 3},
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Status != "READY_FOR_RPC" {
		t.Fatalf(
			"unexpected status: %s",
			result.Status,
		)
	}
}
