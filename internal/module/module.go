package module

type State int

const (
    Disabled State = iota
    Registered
    Running
    Stopped
)

type Module interface {
    Name() string
    Version() string
    Priority() int
    Dependencies() []string

    Start() error
    Stop() error
}

type Base struct {
    name         string
    version      string
    priority     int
    dependencies []string
    state        State
}

func New(name string) *Base {
    return &Base{
        name:         name,
        version:      "1.0.0",
        priority:     0,
        dependencies: []string{},
        state:        Registered,
    }
}

func (b *Base) Name() string {
    return b.name
}

func (b *Base) Version() string {
    return b.version
}

func (b *Base) Priority() int {
    return b.priority
}

func (b *Base) Dependencies() []string {
    return b.dependencies
}

func (b *Base) Start() error {
    b.state = Running
    return nil
}

func (b *Base) Stop() error {
    b.state = Stopped
    return nil
}

func (b *Base) State() State {
    return b.state
}

func (b *Base) SetPriority(v int) {
    b.priority = v
}

func (b *Base) SetVersion(v string) {
    b.version = v
}

func (b *Base) AddDependency(name string) {
    b.dependencies = append(b.dependencies, name)
}
