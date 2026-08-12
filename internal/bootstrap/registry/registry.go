package registry

import (
	"github.com/mucize/mios/internal/container"
)

type Registry struct {
	container *container.Container
}

func New() *Registry {
	return &Registry{
		container: container.New(),
	}
}

func (r *Registry) Container() *container.Container {
	return r.container
}

func (r *Registry) Register(name string, svc any) {
	r.container.Register(name, svc)
}

func (r *Registry) Resolve(name string) (any, error) {
	return r.container.Resolve(name)
}

func (r *Registry) MustResolve(name string) any {
	return r.container.MustResolve(name)
}

func (r *Registry) Count() int {
	return r.container.Count()
}

func (r *Registry) Clear() {
	r.container.Clear()
}
