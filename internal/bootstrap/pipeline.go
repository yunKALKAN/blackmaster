package bootstrap

type Stage struct {
	Name string
	Run  func() error
}

type Pipeline struct {
	stages []Stage
}

func NewPipeline() *Pipeline {
	return &Pipeline{
		stages: make([]Stage, 0),
	}
}

func (p *Pipeline) Add(name string, run func() error) {
	p.stages = append(p.stages, Stage{
		Name: name,
		Run:  run,
	})
}

func (p *Pipeline) Execute() error {

	for _, stage := range p.stages {

		if err := stage.Run(); err != nil {
			return err
		}
	}

	return nil
}
