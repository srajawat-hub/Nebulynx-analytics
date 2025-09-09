package routes

import (
	"nebulynx-dex-be/pkg/database"
	"nebulynx-dex-be/pkg/logger"

	"github.com/gorilla/mux"
)

// SetupAPIRoutes configures all the API routes (excluding WebSocket)
func SetupAPIRoutes(router *mux.Router, db *database.Database, logger *logger.Logger) {
	// API routes
	api := router.PathPrefix("/api/v1").Subrouter()

	// Setup different API route groups
	SetupHealthRoutes(api, logger)
	SetupUserRoutes(api, db, logger)
}
