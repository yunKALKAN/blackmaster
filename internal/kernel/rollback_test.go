package kernel

import (
	"errors"
	"testing"
)

type rollbackModule struct {
	name     string
	requires []string

	fail bool

	started *int
	stopped *int
}

func (m *rollbackModule) Name() string {
	return m.name
}

func (m *rollbackModule) Requires() []string {
	return m.requires
}

func (m *rollbackModule) Start() error {

	*m.started++

	if m.fail {
		return errors.New("boom")
	}

	return nil
}

func (m *rollbackModule) Stop() error {

	*m.stopped++

	return nil
}

func TestRegistryRollback(t *testing.T) {

	started := 0
	stopped := 0

	r := NewRegistry()

	r.Register(&rollbackModule{
		name:    "Logger",
		started: &started,
		stopped: &stopped,
	})

	r.Register(&rollbackModule{
		name:     "EventBus",
		requires: []string{"Logger"},
		fail:     true,
		started:  &started,
		stopped:  &stopped,
	})

	err := r.StartAll()

	if err == nil {
		t.Fatal("expected start failure")
	}

	if started != 2 {
		t.Fatalf("expected 2 start attempts got %d", started)
	}

	if stopped != 1 {
		t.Fatalf("expected rollback stop got %d", stopped)
	}
}
