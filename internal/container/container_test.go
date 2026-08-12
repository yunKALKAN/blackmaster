package container

import "testing"

func TestNewContainer(t *testing.T) {

	c := New()

	if c == nil {
		t.Fatal("container is nil")
	}

	if c.Count() != 0 {
		t.Fatalf("expected empty container, got %d", c.Count())
	}
}

func TestRegisterResolve(t *testing.T) {

	c := New()

	c.Register("logger", "LOGGER")

	v, err := c.Resolve("logger")
	if err != nil {
		t.Fatal(err)
	}

	if v.(string) != "LOGGER" {
		t.Fatal("unexpected service")
	}
}

func TestHas(t *testing.T) {

	c := New()

	c.Register("runtime", 123)

	if !c.Has("runtime") {
		t.Fatal("service should exist")
	}

	if c.Has("missing") {
		t.Fatal("missing service reported as existing")
	}
}

func TestRemove(t *testing.T) {

	c := New()

	c.Register("svc", 1)

	c.Remove("svc")

	if c.Has("svc") {
		t.Fatal("service should be removed")
	}
}

func TestClear(t *testing.T) {

	c := New()

	c.Register("a", 1)
	c.Register("b", 2)

	c.Clear()

	if c.Count() != 0 {
		t.Fatal("container should be empty")
	}
}

func TestResolveMissing(t *testing.T) {

	c := New()

	if _, err := c.Resolve("missing"); err == nil {
		t.Fatal("expected resolve error")
	}
}

func TestMustResolvePanics(t *testing.T) {

	c := New()

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()

	c.MustResolve("missing")
}
