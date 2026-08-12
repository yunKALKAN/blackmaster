package intent

import "testing"

func TestNewIntent(t *testing.T) {

	i := New(
		"intent-001",
		"payment.execute",
		"wallet-1",
		"user",
	)

	if i.ID != "intent-001" {
		t.Fatal("invalid id")
	}

	if i.Action != "payment.execute" {
		t.Fatal("invalid action")
	}

	if i.Target != "wallet-1" {
		t.Fatal("invalid target")
	}

	if i.Actor != "user" {
		t.Fatal("invalid actor")
	}

	if i.Metadata == nil {
		t.Fatal("metadata nil")
	}
}
