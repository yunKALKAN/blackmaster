package status

type Item struct {
	Name   string
	Status string
}

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) Snapshot() []Item {

	return []Item{

		{Name: "Kernel", Status: "ONLINE"},
		{Name: "Bootstrap", Status: "ONLINE"},
		{Name: "Runtime", Status: "ONLINE"},
		{Name: "Container", Status: "ONLINE"},
		{Name: "PluginManager", Status: "ONLINE"},
	}
}
