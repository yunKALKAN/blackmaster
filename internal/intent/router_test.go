package intent

import "testing"

func TestRouterDispatch(t *testing.T) {

	r := NewRouter()

	called := false

	r.Register("payment.execute", func(i *Intent) error {
		called = true
		return nil
	})

	intent := New(
		"id-1",
		"payment.execute",
		"wallet-1",
		"user",
	)

	if err := r.Dispatch(intent); err != nil {
		t.Fatal(err)
	}

	if !called {
		t.Fatal("handler not called")
	}
}

func TestRouterUnknownAction(t *testing.T) {

	r := NewRouter()

	intent := New(
		"id-2",
		"unknown.action",
		"wallet-1",
		"user",
	)

	if err := r.Dispatch(intent); err == nil {
		t.Fatal("expected unknown action error")
	}
}
