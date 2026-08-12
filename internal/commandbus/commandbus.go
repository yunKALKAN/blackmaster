package commandbus

import (
	"errors"
	"sync"
)

type Command struct {
	Name    string
	Payload any
}

type Handler func(Command) error

type Bus struct {
	mu       sync.RWMutex
	handlers map[string]Handler
}

func New() *Bus {
	return &Bus{
		handlers: make(map[string]Handler),
	}
}

func (b *Bus) Register(name string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.handlers[name] = h
}

func (b *Bus) Execute(cmd Command) error {

	b.mu.RLock()
	h, ok := b.handlers[cmd.Name]
	b.mu.RUnlock()

	if !ok {
		return errors.New("command handler not found")
	}

	return h(cmd)
}

func (b *Bus) Count() int {
	b.mu.RLock()
	defer b.mu.RUnlock()

	return len(b.handlers)
}
