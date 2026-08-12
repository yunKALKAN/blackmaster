package runtime

import "testing"

func TestHealthStopped(t *testing.T) {
	r := New()

	h := r.Health()

	if h.Healthy {
		t.Fatal("expected unhealthy runtime")
	}

	if h.State != StateStopped {
		t.Fatalf("expected stopped state, got %v", h.State)
	}

	if h.ModuleCount != 0 {
		t.Fatalf("expected 0 modules, got %d", h.ModuleCount)
	}
}

func TestHealthRunning(t *testing.T) {
	r := New()

	r.Register("Kernel")
	r.Register("Runtime")

	if err := r.Start(); err != nil {
		t.Fatal(err)
	}

	h := r.Health()

	if !h.Healthy {
		t.Fatal("expected healthy runtime")
	}

	if h.State != StateRunning {
		t.Fatalf("expected running state, got %v", h.State)
	}

	if h.ModuleCount != 2 {
		t.Fatalf("expected 2 modules, got %d", h.ModuleCount)
	}

	if h.StartedAt.IsZero() {
		t.Fatal("startedAt not set")
	}

	if h.Uptime < 0 {
		t.Fatal("invalid uptime")
	}
}
