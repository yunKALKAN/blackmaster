package app

import "github.com/mucize/mios/internal/bootstrap/runtime"

func (a *App) Bootstrap() error {

	rt := runtime.New()

	if err := rt.Start(); err != nil {
		return err
	}

	return nil
}
