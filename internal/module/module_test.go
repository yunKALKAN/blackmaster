package module

import "testing"

func TestNew(t *testing.T) {

	m := New("logger")

	if m == nil {
		t.Fatal("module is nil")
	}

	if m.Name() != "logger" {
		t.Fatalf("expected logger, got %s", m.Name())
	}
}

func TestLifecycle(t *testing.T) {

	m := New("eventbus")

	if err := m.Start(); err != nil {
		t.Fatal(err)
	}

	if err := m.Stop(); err != nil {
		t.Fatal(err)
	}
}
