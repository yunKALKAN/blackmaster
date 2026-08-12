package kernel

import "testing"

func TestNewKernel(t *testing.T) {

	k := NewKernel()

	if k == nil {
		t.Fatal("kernel is nil")
	}

	if k.State() != StateStopped {
		t.Fatalf("expected STOPPED got %v", k.State())
	}
}

func TestShutdownStopped(t *testing.T) {

	k := NewKernel()

	if err := k.Shutdown(); err != nil {
		t.Fatal(err)
	}

	if k.State() != StateStopped {
		t.Fatalf("expected STOPPED got %v", k.State())
	}
}
