package stage

type Stage interface {
	Name() string
	Run() error
}
