package lifecycle

import "testing"

func TestNew(t *testing.T) {

	m := New()

	if m == nil {
		t.Fatal("manager is nil")
	}

	if m.State() != StateStopped {
		t.Fatal("expected STOPPED")
	}

	if m.Running() {
		t.Fatal("should not be running")
	}
}

func TestStartStop(t *testing.T) {

	m := New()

	m.Start()

	if !m.Running() {
		t.Fatal("expected running")
	}

	if m.State() != StateRunning {
		t.Fatal("expected RUNNING")
	}

	m.Stop()

	if m.Running() {
		t.Fatal("expected stopped")
	}

	if m.State() != StateStopped {
		t.Fatal("expected STOPPED")
	}
}
