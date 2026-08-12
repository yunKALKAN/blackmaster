package kernel

import (
	"fmt"

	"github.com/mucize/mios/internal/agent"
	"github.com/mucize/mios/internal/commandbus"
	"github.com/mucize/mios/internal/config"
	"github.com/mucize/mios/internal/eventbus"
	"github.com/mucize/mios/internal/logger"
	"github.com/mucize/mios/internal/runtime"
	"github.com/mucize/mios/internal/scheduler"
	"github.com/mucize/mios/internal/service"
)

func (k *Kernel) Boot() error {

	k.mu.Lock()
	defer k.mu.Unlock()

	if k.state == StateRunning {
		return nil
	}

	fmt.Println("[Kernel] Boot Sequence")

	k.state = StateBooting

	cfg, err := config.Load("config.json")
	if err != nil {
		return err
	}

	k.cfg = cfg
	k.log = logger.Get()

	k.log.Info("Kernel starting")

	k.runtime = runtime.New()

	if err := k.runtime.Start(); err != nil {
		return err
	}

	k.eventbus = eventbus.New()
	k.scheduler = scheduler.New()
	k.agents = agent.New()
	k.commands = commandbus.New()
	k.services = service.New()

	// Register real lifecycle modules.
	k.registry.Register(NewLoggerModule())
	k.registry.Register(NewEventBusModule())

	// Temporary registrations until real modules are implemented.
	k.runtime.Register("Kernel")
	k.runtime.Register("Runtime")
	k.runtime.Register("Logger")
	k.runtime.Register("Config")
	k.runtime.Register("EventBus")
	k.runtime.Register("Scheduler")
	k.runtime.Register("AgentRegistry")
	k.runtime.Register("CommandBus")
	k.runtime.Register("ServiceRegistry")

	if err := k.registry.StartAll(); err != nil {
		return err
	}

	k.eventbus.Subscribe("system.boot", func(e eventbus.Event) {
		k.log.Info("Event : " + e.Name)
	})

	k.eventbus.Publish(eventbus.Event{
		Name: "system.boot",
	})

	k.state = StateRunning

	k.log.Info("Kernel online")

	fmt.Println("[Kernel] Boot Complete")

	return nil
}
