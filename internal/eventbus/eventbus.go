package eventbus

import "sync"

type Event struct {
	Name string
	Data any
}

type Handler func(Event)

type EventBus struct {
	mu          sync.RWMutex
	subscribers map[string][]Handler
}

func New() *EventBus {
	return &EventBus{
		subscribers: make(map[string][]Handler),
	}
}

func (b *EventBus) Subscribe(event string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.subscribers[event] = append(b.subscribers[event], h)
}

func (b *EventBus) Publish(e Event) {

	b.mu.RLock()

	handlers := append([]Handler(nil), b.subscribers[e.Name]...)

	b.mu.RUnlock()

	for _, h := range handlers {
		go h(e)
	}
}
