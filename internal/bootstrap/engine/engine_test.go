package engine

import (
	"testing"

	"github.com/mucize/mios/internal/module"
)

func TestNew(t *testing.T) {

	e := New()

	if e == nil {
		t.Fatal("engine is nil")
	}

	if e.Container() == nil {
		t.Fatal("container is nil")
	}

	if e.Lifecycle() == nil {
		t.Fatal("lifecycle is nil")
	}

	if len(e.Modules()) != 0 {
		t.Fatal("expected no modules")
	}
}

func TestRegister(t *testing.T) {

	e := New()

	e.Register(module.New("logger"))

	if len(e.Modules()) != 1 {
		t.Fatal("module not registered")
	}
}

func TestStartStop(t *testing.T) {

	e := New()

	e.Register(module.New("logger"))

	if err := e.Start(); err != nil {
		t.Fatal(err)
	}

	if !e.Lifecycle().Running() {
		t.Fatal("engine should be running")
	}

	if err := e.Stop(); err != nil {
		t.Fatal(err)
	}

	if e.Lifecycle().Running() {
		t.Fatal("engine should be stopped")
	}
}
