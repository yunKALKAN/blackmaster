package state

import (
	"sync"
)

type Status string

const (
	StatusCreated  Status = "CREATED"
	StatusStarting Status = "STARTING"
	StatusRunning  Status = "RUNNING"
	StatusStopping Status = "STOPPING"
	StatusStopped  Status = "STOPPED"
	StatusFailed   Status = "FAILED"
)

type Manager struct {
	mu     sync.RWMutex
	status Status
}

func New() *Manager {
	return &Manager{
		status: StatusCreated,
	}
}

func (m *Manager) Set(s Status) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.status = s
}

func (m *Manager) Get() Status {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.status
}
