package runtime

import (
	"testing"
	"time"
)

func TestNewRuntime(t *testing.T) {
	r := New()

	if r == nil {
		t.Fatal("runtime is nil")
	}

	if r.State() != StateStopped {
		t.Fatalf("expected StateStopped, got %v", r.State())
	}

	if len(r.Modules()) != 0 {
		t.Fatalf("expected no modules, got %d", len(r.Modules()))
	}
}

func TestStartStop(t *testing.T) {
	r := New()

	if err := r.Start(); err != nil {
		t.Fatalf("start failed: %v", err)
	}

	if r.State() != StateRunning {
		t.Fatalf("expected running state, got %v", r.State())
	}

	if r.StartedAt().IsZero() {
		t.Fatal("startedAt not set")
	}

	if err := r.Stop(); err != nil {
		t.Fatalf("stop failed: %v", err)
	}

	if r.State() != StateStopped {
		t.Fatalf("expected stopped state, got %v", r.State())
	}
}

func TestRestart(t *testing.T) {
	r := New()

	if err := r.Start(); err != nil {
		t.Fatal(err)
	}

	first := r.StartedAt()

	time.Sleep(5 * time.Millisecond)

	if err := r.Restart(); err != nil {
		t.Fatal(err)
	}

	if r.State() != StateRunning {
		t.Fatal("expected running state")
	}

	if r.StartedAt().Equal(first) {
		t.Fatal("restart did not refresh start time")
	}
}

func TestRegisterModules(t *testing.T) {
	r := New()

	r.Register("Kernel")
	r.Register("Runtime")
	r.Register("Logger")

	m := r.Modules()

	if len(m) != 3 {
		t.Fatalf("expected 3 modules got %d", len(m))
	}

	if m[0] != "Kernel" {
		t.Fatal("module order mismatch")
	}

	m[0] = "Changed"

	if r.Modules()[0] != "Kernel" {
		t.Fatal("Modules() must return a copy")
	}
}

func TestInvalidTransitions(t *testing.T) {
	r := New()

	if err := r.Stop(); err == nil {
		t.Fatal("expected invalid transition")
	}

	if err := r.Start(); err != nil {
		t.Fatal(err)
	}

	if err := r.Start(); err == nil {
		t.Fatal("expected invalid transition")
	}
}
