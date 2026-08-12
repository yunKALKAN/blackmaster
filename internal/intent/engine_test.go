package intent

import "testing"

func TestEngineExecute(t *testing.T) {

	engine := NewEngine()

	called := false

	engine.Register("payment.execute", func(i *Intent) error {
		called = true
		return nil
	})

	intent := New(
		"intent-100",
		"payment.execute",
		"wallet-1",
		"user",
	)

	if err := engine.Execute(intent); err != nil {
		t.Fatal(err)
	}

	if !called {
		t.Fatal("engine did not execute handler")
	}
}
