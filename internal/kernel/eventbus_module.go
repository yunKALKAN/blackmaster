package kernel

import "github.com/mucize/mios/internal/eventbus"

// EventBusModule integrates the event bus into the kernel lifecycle.
type EventBusModule struct {
	bus *eventbus.EventBus
}

func NewEventBusModule() *EventBusModule {
	return &EventBusModule{}
}

func (m *EventBusModule) Name() string {
	return "EventBus"
}

func (m *EventBusModule) Requires() []string {
	return []string{"Logger"}
}

func (m *EventBusModule) Start() error {
	m.bus = eventbus.New()
	return nil
}

func (m *EventBusModule) Stop() error {
	m.bus = nil
	return nil
}
