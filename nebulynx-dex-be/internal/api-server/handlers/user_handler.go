package api_handlers

import (
	"encoding/json"
	api_services "nebulynx-dex-be/internal/api-server/services"
	"nebulynx-dex-be/internal/shared/models"
	"nebulynx-dex-be/internal/shared/repositories"
	"nebulynx-dex-be/pkg/database"
	"nebulynx-dex-be/pkg/logger"
	"nebulynx-dex-be/pkg/response"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type UserHandler struct {
	userService *api_services.UserService
	logger      *logger.Logger
}

func NewUserHandler(db *database.Database, logger *logger.Logger) *UserHandler {
	userRepo := repositories.NewUserRepository(db)
	userService := api_services.NewUserService(userRepo, logger)

	return &UserHandler{
		userService: userService,
		logger:      logger,
	}
}

func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.userService.GetAllUsers()
	if err != nil {
		h.logger.Error("Failed to get users", "error", err)
		response.InternalServerError(w, "Failed to retrieve users", err)
		return
	}

	response.Success(w, "Users retrieved successfully", map[string]interface{}{
		"users": users,
		"count": len(users),
	})
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr := vars["id"]

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		h.logger.Error("Invalid user ID format", "error", err, "user_id", userIDStr)
		response.BadRequest(w, "Invalid user ID format")
		return
	}

	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		h.logger.Error("Failed to get user", "error", err, "user_id", userID)
		response.NotFound(w, "User not found")
		return
	}

	response.Success(w, "User retrieved successfully", user)
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode request", "error", err)
		response.BadRequest(w, "Invalid request body")
		return
	}

	// Basic validation
	if req.Email == "" || req.Name == "" {
		response.BadRequest(w, "Email and name are required")
		return
	}

	user, err := h.userService.CreateUser(req)
	if err != nil {
		h.logger.Error("Failed to create user", "error", err)
		response.BadRequest(w, err.Error())
		return
	}

	response.Created(w, "User created successfully", user)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr := vars["id"]

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		h.logger.Error("Invalid user ID format", "error", err, "user_id", userIDStr)
		response.BadRequest(w, "Invalid user ID format")
		return
	}

	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode request", "error", err)
		response.BadRequest(w, "Invalid request body")
		return
	}

	// Basic validation
	if req.Email == "" || req.Name == "" {
		response.BadRequest(w, "Email and name are required")
		return
	}

	user, err := h.userService.UpdateUser(userID, req)
	if err != nil {
		h.logger.Error("Failed to update user", "error", err, "user_id", userID)
		response.BadRequest(w, err.Error())
		return
	}

	response.Success(w, "User updated successfully", user)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userIDStr := vars["id"]

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		h.logger.Error("Invalid user ID format", "error", err, "user_id", userIDStr)
		response.BadRequest(w, "Invalid user ID format")
		return
	}

	err = h.userService.DeleteUser(userID)
	if err != nil {
		h.logger.Error("Failed to delete user", "error", err, "user_id", userID)
		response.BadRequest(w, err.Error())
		return
	}

	response.Success(w, "User deleted successfully", nil)
}
