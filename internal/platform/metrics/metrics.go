package metrics

import (
	"sync"
	"sync/atomic"
	"time"
)

type Counter struct {
	value atomic.Int64
}

func (c *Counter) Inc() {
	c.value.Add(1)
}

func (c *Counter) Add(v int64) {
	c.value.Add(v)
}

func (c *Counter) Value() int64 {
	return c.value.Load()
}

type Gauge struct {
	mu sync.RWMutex
	v  float64
}

func (g *Gauge) Set(v float64) {

	g.mu.Lock()
	defer g.mu.Unlock()

	g.v = v
}

func (g *Gauge) Value() float64 {

	g.mu.RLock()
	defer g.mu.RUnlock()

	return g.v
}

type Metrics struct {
	StartedAt time.Time

	Counters map[string]*Counter

	Gauges map[string]*Gauge

	mu sync.RWMutex
}

func New() *Metrics {

	return &Metrics{

		StartedAt: time.Now(),

		Counters: make(map[string]*Counter),

		Gauges: make(map[string]*Gauge),
	}
}

func (m *Metrics) Counter(name string) *Counter {

	m.mu.Lock()
	defer m.mu.Unlock()

	if c, ok := m.Counters[name]; ok {

		return c
	}

	c := &Counter{}

	m.Counters[name] = c

	return c
}

func (m *Metrics) Gauge(name string) *Gauge {

	m.mu.Lock()
	defer m.mu.Unlock()

	if g, ok := m.Gauges[name]; ok {

		return g
	}

	g := &Gauge{}

	m.Gauges[name] = g

	return g
}
