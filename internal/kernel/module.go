package kernel

// Module represents a kernel managed component.
type Module interface {
	Name() string

	Requires() []string

	Start() error

	Stop() error
}

// NamedModule is a temporary implementation.
type NamedModule struct {
	name string

	requires []string
}

func NewNamedModule(
	name string,
	requires ...string,
) *NamedModule {

	return &NamedModule{

		name: name,

		requires: requires,
	}
}

func (m *NamedModule) Name() string {

	return m.name
}

func (m *NamedModule) Requires() []string {

	out := make([]string, len(m.requires))

	copy(out, m.requires)

	return out
}

func (m *NamedModule) Start() error {

	return nil
}

func (m *NamedModule) Stop() error {

	return nil
}
