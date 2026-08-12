package kernel

import "fmt"

// Shutdown gracefully stops the kernel.
func (k *Kernel) Shutdown() error {

	k.mu.Lock()
	defer k.mu.Unlock()

	if k.state == StateStopped {
		return nil
	}

	if k.registry != nil {
		if err := k.registry.StopAll(); err != nil {
			return err
		}
	}

	if k.runtime != nil {
		if err := k.runtime.Stop(); err != nil {
			return err
		}
	}

	k.state = StateStopped

	if k.log != nil {
		k.log.Info("Kernel shutdown complete")
	}

	fmt.Println("[Kernel] Shutdown Complete")

	return nil
}
