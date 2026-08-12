package module

import "errors"

var (
	ErrCircularDependency = errors.New("circular module dependency")
	ErrDependencyMissing  = errors.New("module dependency missing")
)
