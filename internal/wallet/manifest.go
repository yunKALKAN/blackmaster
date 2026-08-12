package wallet

// Manifest Wallet Registry manifest'ini temsil eder
type Manifest struct {
	Name         string
	Version      string
	Author       string
	Dependencies []string
	Capabilities []string
}

// Manifest Wallet Registry manifest'ini döner
func GetManifest() *Manifest {
	return &Manifest{
		Name:    "Wallet Registry",
		Version: "1.0.0",
		Author:  "BLACKMASTER",
		Dependencies: []string{
			"blockchain",
			"controlplane",
		},
		Capabilities: []string{
			"registry",
			"resolution",
			"lifecycle",
		},
	}
}
