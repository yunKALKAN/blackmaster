package kernel

import "fmt"

// Shutdown gracefully stops the kernel.
func (k *Kernel) Shutdown() error {

k.mu.Lock()
defer k.mu.Unlock()

if k.state == StateStopped {
return nil
}

k.log.Info("Kernel shutting down")

if k.runtime != nil {
_ = k.runtime.Stop()
}

k.state = StateStopped

fmt.Println("[Kernel] Shutdown Complete")

return nil
}
