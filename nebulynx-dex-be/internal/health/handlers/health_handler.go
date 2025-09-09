package health_handlers

import (
	"nebulynx-dex-be/pkg/logger"
	"nebulynx-dex-be/pkg/response"
	"net/http"
)

type HealthHandler struct {
	logger *logger.Logger
}

func NewHealthHandler(logger *logger.Logger) *HealthHandler {
	return &HealthHandler{
		logger: logger,
	}
}

func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	response.Success(w, "Nirvana AI MVP Backend is running", map[string]interface{}{
		"status":  "healthy",
		"version": "1.0.0",
		"service": "health-check",
	})
}
