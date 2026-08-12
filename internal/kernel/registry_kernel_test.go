package kernel

import "testing"

func TestKernelRegistryExists(t *testing.T) {

	k := NewKernel()

	if k.registry == nil {
		t.Fatal("registry is nil")
	}

	if k.registry.Count() != 0 {
		t.Fatal("registry should be empty")
	}
}
