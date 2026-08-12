package bootstrap

import "github.com/mucize/mios/internal/platform/metrics"

func (b *Builder) Metrics() error {

	m := metrics.New()

	return b.container.Register("metrics", m)

}
