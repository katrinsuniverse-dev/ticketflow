package main

import (
	"log"
	"ticketflow/config"
	"ticketflow/internal/app"
)

func main() {

	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("config.NewConfig: %v", err)
	}

	app.NewApp(cfg).Run()
}
