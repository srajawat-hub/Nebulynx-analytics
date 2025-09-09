package routes

import (
	api_handlers "nebulynx-dex-be/internal/api-server/handlers"
	"nebulynx-dex-be/pkg/database"
	"nebulynx-dex-be/pkg/logger"

	"github.com/gorilla/mux"
)

// SetupUserRoutes configures user-related routes
func SetupUserRoutes(router *mux.Router, db *database.Database, logger *logger.Logger) {
	userHandler := api_handlers.NewUserHandler(db, logger)

	// User routes
	userRoutes := router.PathPrefix("/users").Subrouter()
	userRoutes.HandleFunc("", userHandler.GetUsers).Methods("GET")
	userRoutes.HandleFunc("", userHandler.CreateUser).Methods("POST")
	userRoutes.HandleFunc("/{id}", userHandler.GetUser).Methods("GET")
	userRoutes.HandleFunc("/{id}", userHandler.UpdateUser).Methods("PUT")
	userRoutes.HandleFunc("/{id}", userHandler.DeleteUser).Methods("DELETE")
}
