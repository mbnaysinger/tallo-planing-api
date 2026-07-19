package handlers

import (
	"net/http"

	"github.com/mbnaysinger/tallo-planning-api/internal/adapters/middlewares"
)

func SetupRoutes(
	projectHandler *ProjectHandler,
	activityHandler *ActivityHandler,
	boardHandler *BoardHandler,
	summaryHandler *WeeklySummaryHandler,
	squadHandler *SquadHandler,
	authMiddleware *middlewares.AuthMiddleware,
) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "UP", "message": "Serviço tallo-planning-api operando normalmente"}`))
	})

	requireAuth := authMiddleware.RequireAuth
	requireAdmin := func(next http.HandlerFunc) http.HandlerFunc {
		return authMiddleware.RequireRole(middlewares.RoleAdmin, next)
	}

	// ---- Board (carga agregada da semana) ----
	mux.HandleFunc("GET /api/v1/board", requireAuth(boardHandler.Get))

	// ---- Activities ----
	// Ownership e regras por perfil são validados nos services (autorização no backend)
	mux.HandleFunc("POST /api/v1/activities", requireAuth(activityHandler.Create))
	mux.HandleFunc("PUT /api/v1/activities/{id}", requireAuth(activityHandler.Update))
	mux.HandleFunc("PATCH /api/v1/activities/{id}/status", requireAuth(activityHandler.UpdateStatus))
	mux.HandleFunc("PATCH /api/v1/activities/{id}/title", requireAuth(activityHandler.UpdateTitle))
	mux.HandleFunc("DELETE /api/v1/activities/{id}", requireAuth(activityHandler.Delete))
	mux.HandleFunc("POST /api/v1/activities/{id}/clone", requireAuth(activityHandler.Clone))
	mux.HandleFunc("POST /api/v1/activities/reorder", requireAuth(activityHandler.Reorder))
	mux.HandleFunc("POST /api/v1/activities/move-and-reorder", requireAuth(activityHandler.MoveAndReorder))

	// ---- Weekly Summary (Revisão da Semana — ADMIN qualquer pessoa; USER-FULL a própria) ----
	mux.HandleFunc("PUT /api/v1/weekly-summaries", requireAuth(summaryHandler.Save))

	// ---- Squads — primeira amostragem de gate por PERMISSÃO granular ----
	// A permissão squads:manage é composta na role ADMIN via nayz-auth (seed 000007);
	// pode ser concedida a outras roles sem mudança de código aqui.
	requireSquadsManage := func(next http.HandlerFunc) http.HandlerFunc {
		return authMiddleware.RequirePermission("squads:manage", next)
	}
	mux.HandleFunc("GET /api/v1/squads", requireSquadsManage(squadHandler.List))
	mux.HandleFunc("POST /api/v1/squads", requireSquadsManage(squadHandler.Create))
	mux.HandleFunc("PUT /api/v1/squads/{id}", requireSquadsManage(squadHandler.Update))
	mux.HandleFunc("DELETE /api/v1/squads/{id}", requireSquadsManage(squadHandler.Delete))
	mux.HandleFunc("POST /api/v1/squads/{id}/members", requireSquadsManage(squadHandler.AddMember))
	mux.HandleFunc("DELETE /api/v1/squads/{id}/members/{person_id}", requireSquadsManage(squadHandler.RemoveMember))

	// ---- Projects ----
	mux.HandleFunc("GET /api/v1/projects", requireAuth(projectHandler.List))
	mux.HandleFunc("POST /api/v1/projects", requireAdmin(projectHandler.Create))

	return mux
}
