package stage

import "fmt"

type Registry struct {
	stages map[string]Stage
}

func NewRegistry() *Registry {
	return &Registry{
		stages: make(map[string]Stage),
	}
}

func (r *Registry) Register(s Stage) {
	r.stages[s.Name()] = s
}

func (r *Registry) Get(name string) (Stage, error) {
	s, ok := r.stages[name]
	if !ok {
		return nil, fmt.Errorf("stage %q not found", name)
	}
	return s, nil
}

func (r *Registry) Count() int {
	return len(r.stages)
}
