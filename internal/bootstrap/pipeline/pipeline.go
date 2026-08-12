package pipeline

type Stage interface {
	Name() string
	Run() error
}

type Pipeline struct {
	stages []Stage
}

func New() *Pipeline {
	return &Pipeline{
		stages: make([]Stage, 0),
	}
}

func (p *Pipeline) Add(s Stage) {
	p.stages = append(p.stages, s)
}

func (p *Pipeline) Run() error {
	for _, s := range p.stages {
		if err := s.Run(); err != nil {
			return err
		}
	}
	return nil
}

func (p *Pipeline) Count() int {
	return len(p.stages)
}
