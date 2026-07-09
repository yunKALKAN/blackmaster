package runtime

import (
"fmt"
"sync"
"time"
)

type Runtime struct {
mu        sync.RWMutex
startedAt time.Time
modules   []string
}

func New() *Runtime {
return &Runtime{
modules: make([]string, 0),
}
}

func (r *Runtime) Start() {
r.mu.Lock()
defer r.mu.Unlock()

r.startedAt = time.Now()

fmt.Println("[Runtime] Started")
}

func (r *Runtime) Register(name string) {
r.mu.Lock()
defer r.mu.Unlock()

r.modules = append(r.modules, name)

fmt.Println("[Runtime] Module:", name)
}

func (r *Runtime) Modules() []string {
r.mu.RLock()
defer r.mu.RUnlock()

out := make([]string, len(r.modules))
copy(out, r.modules)

return out
}
