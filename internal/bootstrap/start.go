package bootstrap

func (m *Manager) Start() error {

	builder := NewBuilder(m.container)

	p := NewPipeline()

	p.Add("config", builder.Config)
	p.Add("logger", builder.Logger)
	p.Add("metrics", builder.Metrics)
	p.Add("runtime", builder.Runtime)

	return p.Execute()
}
