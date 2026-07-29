package kernel

import "testing"

type mockModule struct {
name string
}

func (m *mockModule) Name() string { return m.name }
func (m *mockModule) Start() error { return nil }
func (m *mockModule) Stop() error  { return nil }

func TestRegistry(t *testing.T) {

r := NewRegistry()

r.Register(&mockModule{name: "A"})
r.Register(&mockModule{name: "B"})

if r.Count() != 2 {
t.Fatalf("expected 2 modules, got %d", r.Count())
}

mods := r.Modules()

if len(mods) != 2 {
t.Fatal("invalid module count")
}

if mods[0].Name() != "A" {
t.Fatal("unexpected first module")
}
}
