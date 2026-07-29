package kernel

// Module represents a kernel managed component.
type Module interface {
Name() string
Start() error
Stop() error
}

// NamedModule is a lightweight module placeholder used
// until concrete module implementations are introduced.
type NamedModule struct {
name string
}

func NewNamedModule(name string) *NamedModule {
return &NamedModule{name: name}
}

func (m *NamedModule) Name() string { return m.name }
func (m *NamedModule) Start() error { return nil }
func (m *NamedModule) Stop() error  { return nil }
