package app

import "testing"

func TestNewApp(t *testing.T) {

	a := New()

	if a == nil {
		t.Fatal("app is nil")
	}

	if a.Kernel() == nil {
		t.Fatal("kernel is nil")
	}
}

func TestRun(t *testing.T) {

	a := New()

	rc := a.Run([]string{
		"mios",
		"wallet",
		"list",
	})

	if rc != 0 {
		t.Fatalf("expected exit code 0, got %d", rc)
	}
}
