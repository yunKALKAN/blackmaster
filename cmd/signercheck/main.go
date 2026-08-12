package main

import (
	"fmt"

	"github.com/mucize/mios/internal/blockchain"
)

func main() {
	s, err := blockchain.NewSigner()
	if err != nil {
		fmt.Println("SIGNER ERROR:", err)
		return
	}

	fmt.Println("SIGNER PUBLIC KEY:", s.PublicKey().String())
	fmt.Println("SIGNER SOURCE:", s.Source())
}
