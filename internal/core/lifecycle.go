package core

import (
	"context"
	"errors"
	"sync"
)

type State string

const (
	Created  State = "CREATED"
	Starting State = "STARTING"
	Running  State = "RUNNING"
	Stopping State = "STOPPING"
	Stopped  State = "STOPPED"
)

type Component interface {
	Name() string
	Start(context.Context) error
	Stop(context.Context) error
}

type Lifecycle struct {
	mu sync.RWMutex

	state State

	components []Component
}

func NewLifecycle() *Lifecycle {

	return &Lifecycle{
		state:      Created,
		components: make([]Component, 0),
	}
}

func (l *Lifecycle) Register(c Component) {

	l.mu.Lock()
	defer l.mu.Unlock()

	l.components = append(l.components, c)
}

func (l *Lifecycle) Components() []Component {

	l.mu.RLock()
	defer l.mu.RUnlock()

	out := make([]Component, len(l.components))

	copy(out, l.components)

	return out
}

func (l *Lifecycle) Start(ctx context.Context) error {

	l.mu.Lock()

	if l.state == Running {

		l.mu.Unlock()

		return nil
	}

	l.state = Starting

	l.mu.Unlock()

	for _, c := range l.Components() {

		if err := c.Start(ctx); err != nil {

			return err
		}
	}

	l.mu.Lock()

	l.state = Running

	l.mu.Unlock()

	return nil
}

func (l *Lifecycle) Stop(ctx context.Context) error {

	l.mu.Lock()

	if l.state != Running {

		l.mu.Unlock()

		return errors.New("lifecycle not running")
	}

	l.state = Stopping

	l.mu.Unlock()

	for _, c := range l.Components() {

		if err := c.Stop(ctx); err != nil {

			return err
		}
	}

	l.mu.Lock()

	l.state = Stopped

	l.mu.Unlock()

	return nil
}

func (l *Lifecycle) State() State {

	l.mu.RLock()
	defer l.mu.RUnlock()

	return l.state
}
