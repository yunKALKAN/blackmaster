package receipt

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// nextReceiptID returns a globally unique receipt identifier.
// It uses 16 bytes of randomness from crypto/rand, making collisions
// practically impossible and removing the need for an in-memory counter.
func nextReceiptID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand should never fail in practice. If it does, panic
		// so we do not silently generate a non-unique ID.
		panic(fmt.Sprintf("receipt id entropy unavailable: %v", err))
	}
	return "RCPT-" + hex.EncodeToString(b)
}
