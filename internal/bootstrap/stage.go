package bootstrap

type BootstrapStage interface {
	Name() string

	Run(*Builder) error
}
