package kernel

import "github.com/mucize/mios/internal/runtime"

// Health represents the current kernel health snapshot.
type Health struct {
State          State                  `json:"state"`
RuntimeHealthy bool                   `json:"runtime_healthy"`
Runtime        *runtime.Health        `json:"runtime,omitempty"`
}

// Health returns the current kernel health snapshot.
func (k *Kernel) Health() Health {

k.mu.RLock()
defer k.mu.RUnlock()

h := Health{
State: k.state,
}

if k.runtime != nil {

rh := k.runtime.Health()

h.RuntimeHealthy = rh.Healthy
h.Runtime = &rh
}

return h
}
