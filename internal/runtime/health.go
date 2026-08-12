package runtime

import "time"

// Health represents the current runtime health snapshot.
type Health struct {
	State       RuntimeState  `json:"state"`
	StartedAt   time.Time     `json:"started_at"`
	Uptime      time.Duration `json:"uptime"`
	ModuleCount int           `json:"module_count"`
	Healthy     bool          `json:"healthy"`
}

// Health returns a snapshot of the runtime state.
func (r *Runtime) Health() Health {
	r.mu.RLock()
	defer r.mu.RUnlock()

	h := Health{
		State:       r.state,
		StartedAt:   r.startedAt,
		ModuleCount: len(r.modules),
		Healthy:     r.state == StateRunning,
	}

	if !r.startedAt.IsZero() {
		h.Uptime = time.Since(r.startedAt)
	}

	return h
}
