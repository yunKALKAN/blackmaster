package squads

import "testing"

func TestRealRPCClientRequiresURL(t *testing.T) {

	_, err := NewRealRPCClient("")

	if err == nil {
		t.Fatal("expected rpc url error")
	}
}

func TestRealRPCClientSubmit(t *testing.T) {

	client, err := NewRealRPCClient(
		"https://api.mainnet-beta.solana.com",
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err := client.Submit(
		[]byte{1, 2, 3},
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Status != "SUBMITTED" {
		t.Fatal("unexpected status")
	}
}
