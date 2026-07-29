package kernel

import "sync"

// Registry manages kernel modules.
type Registry struct {
mu      sync.RWMutex
modules []Module
}

// NewRegistry creates a new module registry.
func NewRegistry() *Registry {
return &Registry{
modules: make([]Module, 0),
}
}

// Register adds a module.
func (r *Registry) Register(m Module) {
r.mu.Lock()
defer r.mu.Unlock()

r.modules = append(r.modules, m)
}

// Modules returns a snapshot of registered modules.
func (r *Registry) Modules() []Module {
r.mu.RLock()
defer r.mu.RUnlock()

out := make([]Module, len(r.modules))
copy(out, r.modules)

return out
}

// Count returns the number of registered modules.
func (r *Registry) Count() int {
r.mu.RLock()
defer r.mu.RUnlock()

return len(r.modules)
}
