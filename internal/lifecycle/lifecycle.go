package lifecycle

import "sync"

type State string

const (
	StateStopped State = "STOPPED"
	StateRunning State = "RUNNING"
)

type Manager struct {
	mu    sync.RWMutex
	state State
}

func New() *Manager {
	return &Manager{
		state: StateStopped,
	}
}

func (m *Manager) Start() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.state = StateRunning
}

func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.state = StateStopped
}

func (m *Manager) State() State {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.state
}

func (m *Manager) Running() bool {
	return m.State() == StateRunning
}
