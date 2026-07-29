package runtime

import (
	"github.com/mucize/mios/internal/bootstrap/engine"
	"github.com/mucize/mios/internal/bootstrap/services"
	"github.com/mucize/mios/internal/bootstrap/state"
)

type Runtime struct {
	engine *engine.Engine
	state  *state.Manager
}

func New() *Runtime {

	e := engine.New()

	r := &Runtime{
		engine: e,
		state:  state.New(),
	}

	_ = services.New(e).Register()

	return r
}

func (r *Runtime) Engine() *engine.Engine {
	return r.engine
}

func (r *Runtime) State() *state.Manager {
	return r.state
}

func (r *Runtime) Start() error {

	r.state.Set(state.StatusStarting)

	if err := r.engine.Start(); err != nil {
		r.state.Set(state.StatusFailed)
		return err
	}

	r.state.Set(state.StatusRunning)

	return nil
}

func (r *Runtime) Stop() error {

	r.state.Set(state.StatusStopping)

	if err := r.engine.Stop(); err != nil {
		r.state.Set(state.StatusFailed)
		return err
	}

	r.state.Set(state.StatusStopped)

	return nil
}
