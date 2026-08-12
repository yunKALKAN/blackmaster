package main

import (
	"fmt"
	"os"

	"github.com/mucize/mios/internal/api"
	"github.com/mucize/mios/internal/config"
)

func main() {
	if err := config.ValidateNetwork(); err != nil {
		fmt.Println("Hata:", err)
		os.Exit(1)
	}

	dataDir := os.Getenv("MIOS_DATA_DIR")
	if dataDir == "" {
		dataDir = "data"
	}

	store, err := api.NewFileStore(dataDir)
	if err != nil {
		fmt.Println("Store hatası:", err)
		os.Exit(1)
	}

	server := api.NewServer(store)
	if err := server.Run(); err != nil {
		fmt.Println("Sunucu hatası:", err)
		os.Exit(1)
	}
}
