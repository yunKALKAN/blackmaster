package app

import "testing"

func TestShutdown(t *testing.T) {

	a := New()

	if err := a.Bootstrap(); err != nil {
		t.Fatal(err)
	}

	if err := a.Shutdown(); err != nil {
		t.Fatal(err)
	}
}
