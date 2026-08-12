package bootstrap

import (
	"github.com/mucize/mios/internal/config"
	"github.com/mucize/mios/internal/core"
)

func (b *Builder) Config() error {

	cfg, err := config.Load("config.json")

	if err != nil {
		return err
	}

	return b.container.RegisterDescriptor(core.ServiceDescriptor{

		ID:       "config",
		Type:     "platform.config",
		Version:  1,
		Scope:    core.Singleton,
		Instance: cfg,
	})
}
