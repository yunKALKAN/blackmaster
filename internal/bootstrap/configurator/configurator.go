package configurator

import (
	"github.com/mucize/mios/internal/bootstrap/builder"
)

type Configurator struct {
	builder *builder.Builder
}

func New() *Configurator {
	return &Configurator{
		builder: builder.New(),
	}
}

func (c *Configurator) Builder() *builder.Builder {
	return c.builder
}

func (c *Configurator) Configure() error {
	_, err := c.builder.Build()
	return err
}
