package factory

import (
	"errors"
	"sync"
)

var (
	ErrFactoryExists   = errors.New("factory already registered")
	ErrFactoryNotFound = errors.New("factory not found")
)

type Registry struct {
	mu        sync.RWMutex
	factories map[string]Factory
}

func NewRegistry() *Registry {
	return &Registry{
		factories: make(map[string]Factory),
	}
}

func (r *Registry) Register(f Factory) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.factories[f.Name()]; ok {
		return ErrFactoryExists
	}

	r.factories[f.Name()] = f

	return nil
}

func (r *Registry) Get(name string) (Factory, error) {

	r.mu.RLock()
	defer r.mu.RUnlock()

	f, ok := r.factories[name]

	if !ok {
		return nil, ErrFactoryNotFound
	}

	return f, nil
}

func (r *Registry) Names() []string {

	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]string, 0, len(r.factories))

	for name := range r.factories {
		out = append(out, name)
	}

	return out
}

func (r *Registry) Count() int {

	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.factories)
}
