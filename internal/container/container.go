package container

import (
	"fmt"
	"sync"
)

type Container struct {
	mu       sync.RWMutex
	services map[string]any
}

func New() *Container {
	return &Container{
		services: make(map[string]any),
	}
}

func (c *Container) Register(name string, svc any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.services[name] = svc
}

func (c *Container) Resolve(name string) (any, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	svc, ok := c.services[name]
	if !ok {
		return nil, fmt.Errorf("service %q not registered", name)
	}

	return svc, nil
}

func (c *Container) MustResolve(name string) any {
	svc, err := c.Resolve(name)
	if err != nil {
		panic(err)
	}

	return svc
}

func (c *Container) Remove(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.services, name)
}

func (c *Container) Has(name string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	_, ok := c.services[name]
	return ok
}

func (c *Container) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return len(c.services)
}

func (c *Container) Names() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	names := make([]string, 0, len(c.services))

	for name := range c.services {
		names = append(names, name)
	}

	return names
}

func (c *Container) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.services = make(map[string]any)
}
