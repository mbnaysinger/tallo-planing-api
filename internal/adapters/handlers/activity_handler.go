package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/mbnaysinger/tallo-planning-api/internal/core/services"
)

type ActivityHandler struct {
	activityService *services.ActivityService
}

func NewActivityHandler(activityService *services.ActivityService) *ActivityHandler {
	return &ActivityHandler{activityService: activityService}
}

func (h *ActivityHandler) Clone(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, `{"error":"ID obrigatório"}`, http.StatusBadRequest)
		return
	}

	cloned, err := h.activityService.CloneActivity(r.Context(), id)
	if err != nil {
		http.Error(w, `{"error":"Erro ao clonar atividade"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(cloned)
}
