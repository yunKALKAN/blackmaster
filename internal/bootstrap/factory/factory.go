package factory

type Factory interface {
Name() string
Build() (any, error)
}
