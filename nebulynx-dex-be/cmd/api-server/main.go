package main

import (
	"fmt"
	"log"
	api_server "nebulynx-dex-be/internal/api-server"
	"nebulynx-dex-be/pkg/config"
	"nebulynx-dex-be/pkg/database"
	"nebulynx-dex-be/pkg/logger"
)

func main() {
	// Initialize logger
	logger := logger.New()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("Failed to load configuration", "error", err)
	}

	// Initialize database connection
	db, err := database.NewConnection(cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect to database", "error", err)
	}
	defer db.Close()

	logger.Info("Database connected successfully")

	// Run migrations
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.User,
		cfg.Database.Password, cfg.Database.DBName, cfg.Database.SSLMode)

	if err := database.RunMigrations(dsn); err != nil {
		logger.Fatal("Failed to run migrations", "error", err)
	}

	// Initialize API server
	srv := api_server.New(cfg, db, logger)

	// Setup routes and middleware
	srv.SetupRoutes()
	srv.SetupMiddleware()

	// Start API server
	if err := srv.Start(); err != nil {
		log.Fatal("API server failed to start:", err)
	} else {
		logger.Info("API server started successfully")
	}
}
