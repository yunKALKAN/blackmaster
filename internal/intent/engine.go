package intent

// Engine is the main entry point for processing intents.
type Engine struct {
	handlers *Handlers
}

func NewEngine() *Engine {
	return &Engine{
		handlers: NewHandlers(),
	}
}

func (e *Engine) Register(action string, fn Handler) {
	e.handlers.Register(action, fn)
}

func (e *Engine) Execute(i *Intent) error {
	return e.handlers.Dispatch(i)
}
