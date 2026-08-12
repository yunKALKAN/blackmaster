package intent

import "testing"

func TestHandlersDispatch(t *testing.T) {

	h := NewHandlers()

	called := false

	h.Register("wallet.list", func(i *Intent) error {
		called = true
		return nil
	})

	intent := New(
		"id-10",
		"wallet.list",
		"default",
		"user",
	)

	if err := h.Dispatch(intent); err != nil {
		t.Fatal(err)
	}

	if !called {
		t.Fatal("handler not executed")
	}
}
