package plugin

type Manifest struct {
	ID string

	Name string

	Version string

	Author string

	Description string

	DependsOn []string

	AutoStart bool
}
