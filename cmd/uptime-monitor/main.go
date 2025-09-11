package main

import (
	"log"

	"github.com/gabvc/syswatcher/internal/infrastructure/config"
	"github.com/gabvc/syswatcher/internal/infrastructure/database"
	"github.com/gabvc/syswatcher/internal/infrastructure/server"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Initialize server
	srv := server.New(cfg, db)

	// Start server
	log.Printf("Starting server on port %s", cfg.Server.Port)
	if err := srv.Start(); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
