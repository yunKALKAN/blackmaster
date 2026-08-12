package kernel

import "testing"

type mockModule struct {
	name     string
	requires []string
}

func (m *mockModule) Name() string { return m.name }

func (m *mockModule) Requires() []string {
	return m.requires
}

func (m *mockModule) Start() error { return nil }

func (m *mockModule) Stop() error { return nil }

func TestRegistry(t *testing.T) {

	r := NewRegistry()

	r.Register(&mockModule{name: "Logger"})
	r.Register(&mockModule{
		name:     "Scheduler",
		requires: []string{"Logger"},
	})

	mods, err := r.Resolve()
	if err != nil {
		t.Fatal(err)
	}

	if len(mods) != 2 {
		t.Fatalf("expected 2 resolved modules, got %d", len(mods))
	}

	if mods[0].Name() != "Logger" {
		t.Fatalf("expected Logger first, got %s", mods[0].Name())
	}

	if mods[1].Name() != "Scheduler" {
		t.Fatalf("expected Scheduler second, got %s", mods[1].Name())
	}
}

func TestRegistryMissingDependency(t *testing.T) {

	r := NewRegistry()

	r.Register(&mockModule{
		name:     "Payment",
		requires: []string{"Wallet"},
	})

	if _, err := r.Resolve(); err == nil {
		t.Fatal("expected dependency error")
	}
}

func TestRegistryCycleDetection(t *testing.T) {

	r := NewRegistry()

	r.Register(&mockModule{
		name:     "A",
		requires: []string{"B"},
	})

	r.Register(&mockModule{
		name:     "B",
		requires: []string{"A"},
	})

	if _, err := r.Resolve(); err == nil {
		t.Fatal("expected dependency cycle error")
	}
}
