package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
	"github.com/mbnaysinger/tallo-planning-api/internal/core/services"
)

type WeeklySummaryHandler struct {
	summaryService *services.WeeklySummaryService
}

func NewWeeklySummaryHandler(summaryService *services.WeeklySummaryService) *WeeklySummaryHandler {
	return &WeeklySummaryHandler{summaryService: summaryService}
}

type SaveSummaryRequest struct {
	PersonID string `json:"person_id"`
	Week     string `json:"week"`
	Comment  string `json:"comment"`
}

// Save faz upsert da revisão da semana (ADMIN — garantido na rota)
func (h *WeeklySummaryHandler) Save(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r)
	if !ok {
		return
	}

	var req SaveSummaryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Formato de JSON inválido")
		return
	}

	summary := &domain.WeeklySummary{PersonID: req.PersonID, Week: req.Week, Comment: req.Comment}
	saved, err := h.summaryService.SaveSummary(r.Context(), actor, summary)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}
