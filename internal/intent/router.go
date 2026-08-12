package intent

import "fmt"

// Handler processes an intent.
type Handler func(*Intent) error

type Router struct {
	handlers map[string]Handler
}

func NewRouter() *Router {
	return &Router{
		handlers: make(map[string]Handler),
	}
}

func (r *Router) Register(action string, h Handler) {
	r.handlers[action] = h
}

func (r *Router) Dispatch(i *Intent) error {
	if err := Validate(i); err != nil {
		return err
	}

	h, ok := r.handlers[i.Action]
	if !ok {
		return fmt.Errorf("no handler registered for action %q", i.Action)
	}

	return h(i)
}
