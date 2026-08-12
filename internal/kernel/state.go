package kernel

func (k *Kernel) State() State {

	k.mu.RLock()
	defer k.mu.RUnlock()

	return k.state
}
