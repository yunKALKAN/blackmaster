package kernel

import "testing"

func TestKernelHealthStopped(t *testing.T) {

	k := NewKernel()

	h := k.Health()

	if h.State != StateStopped {
		t.Fatalf("expected STOPPED got %v", h.State)
	}

	if h.Runtime != nil {
		t.Fatal("runtime should be nil")
	}

	if h.RuntimeHealthy {
		t.Fatal("runtime cannot be healthy")
	}
}
