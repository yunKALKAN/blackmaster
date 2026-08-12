package plugin

import "context"

type Plugin interface {
	Manifest() Manifest

	Start(context.Context) error

	Stop(context.Context) error
}
