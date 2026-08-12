package health

import (
	"sync"
	"time"
)

type Status string

const (
	StatusUp   Status = "UP"
	StatusDown Status = "DOWN"
)

type Check struct {
	Name      string
	Status    Status
	UpdatedAt time.Time
}

type Manager struct {
	mu     sync.RWMutex
	checks map[string]Check
}

func New() *Manager {
	return &Manager{
		checks: make(map[string]Check),
	}
}

func (m *Manager) Set(name string, status Status) {

	m.mu.Lock()
	defer m.mu.Unlock()

	m.checks[name] = Check{
		Name:      name,
		Status:    status,
		UpdatedAt: time.Now(),
	}
}

func (m *Manager) Get(name string) (Check, bool) {

	m.mu.RLock()
	defer m.mu.RUnlock()

	c, ok := m.checks[name]

	return c, ok
}

func (m *Manager) All() []Check {

	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]Check, 0, len(m.checks))

	for _, c := range m.checks {
		out = append(out, c)
	}

	return out
}

func (m *Manager) Count() int {

	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.checks)
}
