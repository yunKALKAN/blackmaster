package service

import (
	"errors"
	"sync"
)

type State string

const (
	Stopped State = "STOPPED"
	Running State = "RUNNING"
)

type Service interface {
	Name() string
	Start() error
	Stop() error
}

type Registry struct {
	mu       sync.RWMutex
	services map[string]Service
}

func New() *Registry {
	return &Registry{
		services: make(map[string]Service),
	}
}

func (r *Registry) Register(s Service) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.services[s.Name()]; ok {
		return errors.New("service already registered")
	}

	r.services[s.Name()] = s

	return nil
}

func (r *Registry) Get(name string) (Service, bool) {

	r.mu.RLock()
	defer r.mu.RUnlock()

	s, ok := r.services[name]

	return s, ok
}

func (r *Registry) Count() int {

	r.mu.RLock()
	defer r.mu.RUnlock()

	return len(r.services)
}

func (r *Registry) StartAll() error {

	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, svc := range r.services {

		if err := svc.Start(); err != nil {
			return err
		}
	}

	return nil
}

func (r *Registry) StopAll() error {

	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, svc := range r.services {

		if err := svc.Stop(); err != nil {
			return err
		}
	}

	return nil
}
