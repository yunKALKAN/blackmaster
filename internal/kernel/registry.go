package kernel

import (
	"fmt"
	"sync"
)

type Registry struct {
	mu      sync.RWMutex
	modules []Module
}

func NewRegistry() *Registry {
	return &Registry{
		modules: make([]Module, 0),
	}
}

func (r *Registry) Register(m Module) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.modules = append(r.modules, m)
}

func (r *Registry) Modules() []Module {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]Module, len(r.modules))
	copy(out, r.modules)
	return out
}

func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.modules)
}

func (r *Registry) Resolve() ([]Module, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	index := make(map[string]Module)
	for _, m := range r.modules {
		index[m.Name()] = m
	}

	visited := map[string]bool{}
	visiting := map[string]bool{}
	var ordered []Module

	var visit func(Module) error

	visit = func(m Module) error {
		name := m.Name()

		if visiting[name] {
			return fmt.Errorf("dependency cycle detected: %s", name)
		}
		if visited[name] {
			return nil
		}

		visiting[name] = true

		for _, dep := range m.Requires() {
			dm, ok := index[dep]
			if !ok {
				return fmt.Errorf("module %q requires missing dependency %q", name, dep)
			}
			if err := visit(dm); err != nil {
				return err
			}
		}

		visiting[name] = false
		visited[name] = true
		ordered = append(ordered, m)

		return nil
	}

	for _, m := range r.modules {
		if err := visit(m); err != nil {
			return nil, err
		}
	}

	return ordered, nil
}

func (r *Registry) StartAll() error {

	mods, err := r.Resolve()
	if err != nil {
		return err
	}

	started := make([]Module, 0, len(mods))

	for _, m := range mods {

		if err := m.Start(); err != nil {

			for i := len(started) - 1; i >= 0; i-- {
				_ = started[i].Stop()
			}

			return fmt.Errorf("start %q failed: %w", m.Name(), err)
		}

		started = append(started, m)
	}

	return nil
}

func (r *Registry) StopAll() error {

	r.mu.RLock()
	defer r.mu.RUnlock()

	for i := len(r.modules) - 1; i >= 0; i-- {
		if err := r.modules[i].Stop(); err != nil {
			return err
		}
	}

	return nil
}
