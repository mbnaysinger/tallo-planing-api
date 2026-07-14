package handlers

import (
	"net/http"

	"github.com/mbnaysinger/tallo-planning-api/internal/adapters/middlewares"
)

func SetupRoutes(
	projectHandler *ProjectHandler,
	activityHandler *ActivityHandler,
	authMiddleware *middlewares.AuthMiddleware,
) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "UP", "message": "Serviço tallo-planning-api operando normalmente"}`))
	})

	// Protected routes
	mux.HandleFunc("GET /api/v1/projects", authMiddleware.RequireAuth(projectHandler.List))
	mux.HandleFunc("POST /api/v1/projects", authMiddleware.RequireAuth(projectHandler.Create))

	mux.HandleFunc("POST /api/v1/activities/{id}/clone", authMiddleware.RequireAuth(activityHandler.Clone))

	return mux
}
