package bootstrap

import "github.com/mucize/mios/internal/core"

type Builder struct {
	container *core.Container
}

func NewBuilder(c *core.Container) *Builder {

	return &Builder{

		container: c,
	}
}
