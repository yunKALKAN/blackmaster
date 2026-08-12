package kernel

// Restart gracefully restarts the kernel.
func (k *Kernel) Restart() error {

	if err := k.Shutdown(); err != nil {
		return err
	}

	return k.Boot()
}
