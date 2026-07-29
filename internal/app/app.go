package app

import (
	"github.com/mucize/mios/internal/bootstrap/boot"
	"github.com/mucize/mios/internal/kernel"
)

type App struct {
	kernel *kernel.Kernel
	boot   *boot.Boot
}

func New() *App {

	return &App{
		kernel: kernel.NewKernel(),
		boot:   boot.New(),
	}
}

func (a *App) Kernel() *kernel.Kernel {
	return a.kernel
}

func (a *App) Boot() *boot.Boot {
	return a.boot
}

func (a *App) Start() error {
	return a.boot.Run()
}

func (a *App) Stop() error {
	return a.boot.Shutdown()
}
