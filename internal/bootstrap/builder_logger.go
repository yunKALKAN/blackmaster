package bootstrap

import (
	"github.com/mucize/mios/internal/core"
	"github.com/mucize/mios/internal/logger"
)

func (b *Builder) Logger() error {

	return b.container.RegisterDescriptor(core.ServiceDescriptor{

		ID: "logger",

		Type: "platform.logger",

		Version: 1,

		Scope: core.Singleton,

		Instance: logger.Get(),
	})
}
