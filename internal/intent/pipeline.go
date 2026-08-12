package intent

// Pipeline is the public entry point for processing intents.
type Pipeline struct {
	engine *Engine
}

func NewPipeline() *Pipeline {
	return &Pipeline{
		engine: NewEngine(),
	}
}

func (p *Pipeline) Register(action string, h Handler) {
	p.engine.Register(action, h)
}

func (p *Pipeline) Execute(i *Intent) error {
	return p.engine.Execute(i)
}
