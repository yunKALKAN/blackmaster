package squads

import "testing"

func TestFinalityRejectEmptySignature(t *testing.T) {

	checker := NewFinalityChecker(
		"https://api.mainnet-beta.solana.com",
	)

	_, err := checker.Check("")

	if err == nil {
		t.Fatal("expected signature error")
	}
}

func TestFinalitySuccess(t *testing.T) {

	checker := NewFinalityChecker(
		"https://api.mainnet-beta.solana.com",
	)

	result, err := checker.Check(
		"TEST_SIGNATURE",
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.Finalized {
		t.Fatal("expected finalized")
	}
}
