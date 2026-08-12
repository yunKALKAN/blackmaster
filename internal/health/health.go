package health

type Status int

const (
	Unknown Status = iota
	Starting
	Running
	Stopped
	Failed
)

type Component struct {
	Name   string
	Status Status
	Error  string
}

type Manager struct {
	components map[string]*Component
}

func New() *Manager {
	return &Manager{
		components: make(map[string]*Component),
	}
}

func (m *Manager) Register(name string) {

	m.components[name] = &Component{
		Name:   name,
		Status: Unknown,
	}
}

func (m *Manager) SetStatus(name string, status Status) {

	if c, ok := m.components[name]; ok {
		c.Status = status
	}
}

func (m *Manager) Fail(name string, err error) {

	if c, ok := m.components[name]; ok {
		c.Status = Failed
		c.Error = err.Error()
	}
}

func (m *Manager) Get(name string) (*Component, bool) {

	c, ok := m.components[name]

	return c, ok
}

func (m *Manager) All() map[string]*Component {

	return m.components
}
