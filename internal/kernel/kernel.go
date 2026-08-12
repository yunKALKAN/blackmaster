package kernel

import (
	"sync"

	"github.com/mucize/mios/internal/agent"
	"github.com/mucize/mios/internal/commandbus"
	"github.com/mucize/mios/internal/config"
	"github.com/mucize/mios/internal/core"
	"github.com/mucize/mios/internal/eventbus"
	"github.com/mucize/mios/internal/logger"
	"github.com/mucize/mios/internal/runtime"
	"github.com/mucize/mios/internal/scheduler"
	"github.com/mucize/mios/internal/service"
)

type State string

const (
	StateStopped State = "STOPPED"
	StateBooting State = "BOOTING"
	StateRunning State = "RUNNING"
)

type Kernel struct {
	mu sync.RWMutex

	state State

	container *core.Container
	registry  *Registry

	cfg *config.Config
	log *logger.Logger

	runtime *runtime.Runtime

	eventbus  *eventbus.EventBus
	scheduler *scheduler.Scheduler
	agents    *agent.Registry
	commands  *commandbus.Bus
	services  *service.Registry
}

func NewKernel() *Kernel {
	return &Kernel{
		state:     StateStopped,
		container: core.NewContainer(),
		registry:  NewRegistry(),
	}
}
