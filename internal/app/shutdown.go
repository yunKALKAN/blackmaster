package app

func (a *App) Shutdown() error {
	return a.kernel.Shutdown()
}
