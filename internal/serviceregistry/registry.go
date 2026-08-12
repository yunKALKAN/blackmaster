package serviceregistry

import "sync"

type Registry struct {
	mu sync.RWMutex

	services map[string]any
}

func New() *Registry {
	return &Registry{
		services: make(map[string]any),
	}
}

func (r *Registry) Register(name string, svc any) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.services[name] = svc
}

func (r *Registry) Resolve(name string) (any, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	svc, ok := r.services[name]

	return svc, ok
}

func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.services)
}
