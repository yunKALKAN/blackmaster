package core

import (
	"errors"
	"sync"
)

var (
	ErrServiceExists   = errors.New("service already registered")
	ErrServiceNotFound = errors.New("service not found")
)

type Scope string

const (
	Singleton Scope = "singleton"
	Transient Scope = "transient"
)

type ServiceDescriptor struct {
	ID       string
	Type     string
	Version  int
	Scope    Scope
	Instance any
}

type Container struct {
	mu       sync.RWMutex
	services map[string]ServiceDescriptor
}

func NewContainer() *Container {

	return &Container{
		services: make(map[string]ServiceDescriptor),
	}
}

func (c *Container) Register(name string, service any) error {

	return c.RegisterDescriptor(ServiceDescriptor{
		ID:       name,
		Type:     name,
		Version:  1,
		Scope:    Singleton,
		Instance: service,
	})
}

func (c *Container) RegisterDescriptor(d ServiceDescriptor) error {

	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.services[d.ID]; ok {
		return ErrServiceExists
	}

	c.services[d.ID] = d

	return nil
}

func (c *Container) Descriptor(id string) (ServiceDescriptor, bool) {

	c.mu.RLock()
	defer c.mu.RUnlock()

	d, ok := c.services[id]

	return d, ok
}

func (c *Container) Get(id string) (any, error) {

	c.mu.RLock()
	defer c.mu.RUnlock()

	d, ok := c.services[id]

	if !ok {
		return nil, ErrServiceNotFound
	}

	return d.Instance, nil
}

func (c *Container) Count() int {

	c.mu.RLock()
	defer c.mu.RUnlock()

	return len(c.services)
}
