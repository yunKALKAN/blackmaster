package factory

import "github.com/mucize/mios/internal/bootstrap/engine"

type Factory interface {
	Name() string
	Build() (*engine.Engine, error)
}

type DefaultFactory struct{}

func New() *DefaultFactory {
	return &DefaultFactory{}
}

func (f *DefaultFactory) Name() string {
	return "default"
}

func (f *DefaultFactory) Build() (*engine.Engine, error) {
	return engine.New(), nil
}
