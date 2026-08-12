package bootstrap

import (
	"github.com/mucize/mios/internal/core"
)

type Manager struct {
	container *core.Container
}

func New(container *core.Container) *Manager {

	return &Manager{
		container: container,
	}
}
