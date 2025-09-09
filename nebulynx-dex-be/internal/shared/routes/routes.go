package routes

import (
	"nebulynx-dex-be/pkg/database"
	"nebulynx-dex-be/pkg/logger"

	"github.com/gorilla/mux"
)

// SetupRoutes configures all the routes for the application (legacy function)
// This is kept for backward compatibility
func SetupRoutes(router *mux.Router, db *database.Database, logger *logger.Logger) {
	// Use the new API routes function
	SetupAPIRoutes(router, db, logger)
}
