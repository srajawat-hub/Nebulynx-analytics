package routes

import (
	health_handlers "nebulynx-dex-be/internal/health/handlers"
	"nebulynx-dex-be/pkg/logger"

	"github.com/gorilla/mux"
)

// SetupHealthRoutes configures health check routes
func SetupHealthRoutes(router *mux.Router, logger *logger.Logger) {
	healthHandler := health_handlers.NewHealthHandler(logger)

	// Health routes
	router.HandleFunc("/health", healthHandler.HealthCheck).Methods("GET")
}
