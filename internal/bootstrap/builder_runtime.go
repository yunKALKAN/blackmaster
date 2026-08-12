package bootstrap

import "github.com/mucize/mios/internal/runtime"

func (b *Builder) Runtime() error {

	r := runtime.New()

	return b.container.Register("runtime", r)

}
