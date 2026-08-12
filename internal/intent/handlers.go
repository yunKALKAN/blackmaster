package intent

// Handlers stores all registered intent handlers.
type Handlers struct {
	router *Router
}

func NewHandlers() *Handlers {
	return &Handlers{
		router: NewRouter(),
	}
}

func (h *Handlers) Router() *Router {
	return h.router
}

func (h *Handlers) Register(action string, fn Handler) {
	h.router.Register(action, fn)
}

func (h *Handlers) Dispatch(i *Intent) error {
	return h.router.Dispatch(i)
}
