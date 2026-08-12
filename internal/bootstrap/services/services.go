package services

import (
	"github.com/mucize/mios/internal/bootstrap/engine"
	"github.com/mucize/mios/internal/config"
	"github.com/mucize/mios/internal/eventbus"
	"github.com/mucize/mios/internal/logger"
	"github.com/mucize/mios/internal/scheduler"
)

type Registrar struct {
	engine *engine.Engine
}

func New(e *engine.Engine) *Registrar {
	return &Registrar{
		engine: e,
	}
}

func (r *Registrar) Register() error {

	c := r.engine.Container()

	c.Register("config", config.Default())

	log := logger.Get()
	c.Register("logger", log)

	c.Register("eventbus", eventbus.New())

	c.Register("scheduler", scheduler.New())

	return nil
}
