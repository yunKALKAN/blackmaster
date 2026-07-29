package engine

import (
	"fmt"
	"sync"

	"github.com/mucize/mios/internal/container"
	"github.com/mucize/mios/internal/lifecycle"
	"github.com/mucize/mios/internal/module"
)

type Engine struct {
	container *container.Container
	lifecycle *lifecycle.Manager

	modules []module.Module
	started []module.Module
	mu      sync.Mutex
}

func New() *Engine {
	return &Engine{
		container: container.New(),
		lifecycle: lifecycle.New(),
		modules:   make([]module.Module, 0),
		started:   make([]module.Module, 0),
	}
}

func (e *Engine) Container() *container.Container {
	return e.container
}

func (e *Engine) Lifecycle() *lifecycle.Manager {
	return e.lifecycle
}

func (e *Engine) Register(m module.Module) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.modules = append(e.modules, m)
}

func (e *Engine) Modules() []module.Module {
	return e.modules
}

func (e *Engine) Start() error {

	e.lifecycle.Start()

	for _, m := range e.modules {
		if err := m.Start(); err != nil {
			return fmt.Errorf("module %s start failed: %w", m.Name(), err)
		}

		e.started = append(e.started, m)
	}

	return nil
}

func (e *Engine) Stop() error {

	for i := len(e.started) - 1; i >= 0; i-- {

		if err := e.started[i].Stop(); err != nil {
			return err
		}
	}

	e.started = nil

	e.lifecycle.Stop()

	return nil
}
