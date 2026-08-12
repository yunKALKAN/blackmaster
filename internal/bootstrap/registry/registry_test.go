package registry

import "testing"

func TestNew(t *testing.T) {

	r := New()

	if r == nil {
		t.Fatal("registry is nil")
	}

	if r.Container() == nil {
		t.Fatal("container is nil")
	}

	if r.Count() != 0 {
		t.Fatal("expected empty registry")
	}
}

func TestRegisterResolve(t *testing.T) {

	r := New()

	r.Register("logger", "LOGGER")

	v, err := r.Resolve("logger")
	if err != nil {
		t.Fatal(err)
	}

	if v.(string) != "LOGGER" {
		t.Fatal("unexpected value")
	}
}

func TestMustResolve(t *testing.T) {

	r := New()

	r.Register("runtime", 123)

	if r.MustResolve("runtime").(int) != 123 {
		t.Fatal("unexpected value")
	}
}

func TestClear(t *testing.T) {

	r := New()

	r.Register("a", 1)
	r.Register("b", 2)

	r.Clear()

	if r.Count() != 0 {
		t.Fatal("registry should be empty")
	}
}
