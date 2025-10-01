package main

import (
	"log"
	"order-service/internal/config"
	"order-service/internal/server"
)

func main() {
	// Load env & config
	cfg := config.Load()

	// Start server
	s := server.New(cfg)
	log.Println("Server running on :" + cfg.Port)
	s.Run()
}
