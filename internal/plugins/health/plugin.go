package health

import (
	"context"

	pluginapi "github.com/mucize/mios/internal/plugin"
)

type Plugin struct{}

func New() *Plugin {
	return &Plugin{}
}

func (p *Plugin) Start(ctx context.Context) error {
	return nil
}

func (p *Plugin) Stop(ctx context.Context) error {
	return nil
}

func (p *Plugin) Manifest() pluginapi.Manifest {
	return pluginapi.Manifest{
		ID:          "health",
		Name:        "Health Plugin",
		Version:     "1.0.0",
		Author:      "BLACKMASTER",
		Description: "System Health Plugin",
		AutoStart:   true,
	}
}
