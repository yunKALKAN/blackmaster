package container

type Lifetime int

const (
    Singleton Lifetime = iota
    Transient
)

type Provider struct {
    Name     string
    Lifetime Lifetime
    Factory  any
}
