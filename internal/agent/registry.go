package agent

import (
	"errors"
	"sync"
	"time"
)

type Status string

const (
	Stopped Status = "STOPPED"
	Running Status = "RUNNING"
)

type Agent struct {
	ID        string
	Name      string
	Version   string
	Status    Status
	StartedAt time.Time
}

type Registry struct {
	mu     sync.RWMutex
	agents map[string]*Agent
}

func New() *Registry {
	return &Registry{
		agents: make(map[string]*Agent),
	}
}

func (r *Registry) Register(a *Agent) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.agents[a.ID]; ok {
		return errors.New("agent already exists")
	}

	r.agents[a.ID] = a

	return nil
}

func (r *Registry) Start(id string) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	a, ok := r.agents[id]

	if !ok {
		return errors.New("agent not found")
	}

	a.Status = Running
	a.StartedAt = time.Now()

	return nil
}

func (r *Registry) Stop(id string) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	a, ok := r.agents[id]

	if !ok {
		return errors.New("agent not found")
	}

	a.Status = Stopped

	return nil
}

func (r *Registry) Count() int {

	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.agents)
}

func (r *Registry) All() []*Agent {

	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*Agent, 0, len(r.agents))

	for _, a := range r.agents {
		list = append(list, a)
	}

	return list
}
