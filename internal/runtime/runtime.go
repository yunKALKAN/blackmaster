package runtime

import (
	"errors"
	"sync"
	"time"
)

// RuntimeState represents the lifecycle state of the runtime.
type RuntimeState int

const (
	StateStopped RuntimeState = iota
	StateStarting
	StateRunning
	StateStopping
)

// ErrInvalidStateTransition is returned when an illegal state transition is attempted.
var ErrInvalidStateTransition = errors.New("invalid runtime state transition")

// Runtime is the core runtime engine.
type Runtime struct {
	mu        sync.RWMutex
	state     RuntimeState
	startedAt time.Time
	modules   []string
}

// New creates a new Runtime instance in Stopped state.
func New() *Runtime {
	return &Runtime{
		state:   StateStopped,
		modules: make([]string, 0),
	}
}

// transitionLocked performs a validated state transition.
// Caller must hold the write lock.
func (r *Runtime) transitionLocked(next RuntimeState) error {
	switch r.state {
	case StateStopped:
		if next != StateStarting {
			return ErrInvalidStateTransition
		}

	case StateStarting:
		if next != StateRunning && next != StateStopped {
			return ErrInvalidStateTransition
		}

	case StateRunning:
		if next != StateStopping {
			return ErrInvalidStateTransition
		}

	case StateStopping:
		if next != StateStopped && next != StateStarting {
			return ErrInvalidStateTransition
		}

	default:
		return ErrInvalidStateTransition
	}

	r.state = next
	return nil
}

// Start transitions the runtime to Running state.
func (r *Runtime) Start() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := r.transitionLocked(StateStarting); err != nil {
		return err
	}

	r.startedAt = time.Now().UTC()

	return r.transitionLocked(StateRunning)
}

// Stop transitions the runtime to Stopped state.
func (r *Runtime) Stop() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := r.transitionLocked(StateStopping); err != nil {
		return err
	}

	return r.transitionLocked(StateStopped)
}

// Restart stops and then starts the runtime.
func (r *Runtime) Restart() error {
	if err := r.Stop(); err != nil {
		return err
	}

	return r.Start()
}

// Register registers a runtime module.
func (r *Runtime) Register(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.modules = append(r.modules, name)
}

// Modules returns a snapshot of registered modules.
func (r *Runtime) Modules() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]string, len(r.modules))
	copy(out, r.modules)

	return out
}

// State returns the current runtime state.
func (r *Runtime) State() RuntimeState {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.state
}

// StartedAt returns the runtime start timestamp.
func (r *Runtime) StartedAt() time.Time {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.startedAt
}
