package builder

import (
	"github.com/mucize/mios/internal/bootstrap/engine"
)

type Builder struct {
	engine *engine.Engine
}

func New() *Builder {
	return &Builder{
		engine: engine.New(),
	}
}

func (b *Builder) Engine() *engine.Engine {
	return b.engine
}

func (b *Builder) Build() (*engine.Engine, error) {
	return b.engine, nil
}
