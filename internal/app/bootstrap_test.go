package app

import "testing"

func TestBootstrap(t *testing.T) {

	a := New()

	if err := a.Bootstrap(); err != nil {
		t.Fatal(err)
	}
}
