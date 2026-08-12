package plugin

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrPluginExists   = errors.New("plugin already registered")
	ErrPluginNotFound = errors.New("plugin not found")
)

type Entry struct {
	Manifest Manifest
	Plugin   Plugin
}

type Manager struct {
	mu      sync.RWMutex
	plugins map[string]Entry
}

func NewManager() *Manager {
	return &Manager{
		plugins: make(map[string]Entry),
	}
}

func (m *Manager) Register(manifest Manifest, plugin Plugin) error {

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.plugins[manifest.ID]; ok {
		return ErrPluginExists
	}

	m.plugins[manifest.ID] = Entry{
		Manifest: manifest,
		Plugin:   plugin,
	}

	return nil
}

func (m *Manager) Start(ctx context.Context) error {

	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, p := range m.plugins {

		if p.Manifest.AutoStart {

			if err := p.Plugin.Start(ctx); err != nil {
				return err
			}
		}
	}

	return nil
}

func (m *Manager) Stop(ctx context.Context) error {

	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, p := range m.plugins {

		if err := p.Plugin.Stop(ctx); err != nil {
			return err
		}
	}

	return nil
}

func (m *Manager) Count() int {

	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.plugins)
}
