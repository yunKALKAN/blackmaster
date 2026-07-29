package boot

import (
	"github.com/mucize/mios/internal/bootstrap/runtime"
)

type Boot struct {
	runtime *runtime.Runtime
}

func New() *Boot {

	return &Boot{
		runtime: runtime.New(),
	}
}

func (b *Boot) Runtime() *runtime.Runtime {
	return b.runtime
}

func (b *Boot) Run() error {
	return b.runtime.Start()
}

func (b *Boot) Shutdown() error {
	return b.runtime.Stop()
}
