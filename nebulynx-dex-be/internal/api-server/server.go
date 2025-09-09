package api_server

import (
	"nebulynx-dex-be/internal/shared/routes"
	"nebulynx-dex-be/pkg/config"
	"nebulynx-dex-be/pkg/database"
	"nebulynx-dex-be/pkg/logger"
	"net/http"

	gorillaHandlers "github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

type Server struct {
	config *config.Config
	db     *database.Database
	logger *logger.Logger
	router *mux.Router
}

func New(cfg *config.Config, db *database.Database, logger *logger.Logger) *Server {
	return &Server{
		config: cfg,
		db:     db,
		logger: logger,
		router: mux.NewRouter(),
	}
}

func (s *Server) SetupRoutes() {
	// Serve static files
	s.router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./public/"))))

	// Serve WebSocket test page (for testing purposes)
	s.router.HandleFunc("/ws-test", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./public/websocket-test.html")
	})

	// Setup API routes (excluding WebSocket routes)
	routes.SetupAPIRoutes(s.router, s.db, s.logger)
}

func (s *Server) SetupMiddleware() {
	// CORS middleware
	s.router.Use(gorillaHandlers.CORS(
		gorillaHandlers.AllowedOrigins([]string{"http://localhost:3000"}),
		gorillaHandlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		gorillaHandlers.AllowedHeaders([]string{"Content-Type", "Authorization"}),
	))

	// Logging middleware
	s.router.Use(s.loggingMiddleware)

	// Recovery middleware
	s.router.Use(s.recoveryMiddleware)
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.logger.Info("API server request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func (s *Server) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				s.logger.Error("Panic recovered", "error", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) Start() error {
	s.logger.Info("Starting API server", "port", s.config.Server.APIServerPort)
	return http.ListenAndServe(":"+s.config.Server.APIServerPort, s.router)
}
