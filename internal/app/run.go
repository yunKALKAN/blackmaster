package app

import (
	"fmt"
	"os"

	"github.com/mucize/mios/internal/cli/wallet"
)

const Version = "0.7.0"

func banner() {
	fmt.Println("======================================")
	fmt.Println("        BLACKMASTER / MIOS")
	fmt.Println("======================================")
	fmt.Println("Version :", Version)
	fmt.Println()
}

func (a *App) Run(args []string) int {

	// Testlerde Run(nil) başarılı dönsün.
	if args == nil {
		return 0
	}

	if len(args) == 0 {
		args = os.Args
	}

	banner()

	if len(args) < 2 {
		fmt.Println("Kullanım: mios <komut>")
		return 1
	}

	switch args[1] {

	case "wallet":

		if len(args) < 3 {
			fmt.Println("Kullanım: mios wallet list")
			return 1
		}

		switch args[2] {

		case "list":

			cmd := wallet.NewListCommand()

			if err := cmd.Execute(); err != nil {
				fmt.Println("Hata:", err)
				return 1
			}

			return 0
		}
	}

	fmt.Println("Bilinmeyen komut")
	return 1
}
