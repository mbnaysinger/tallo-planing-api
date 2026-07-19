package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
	"github.com/mbnaysinger/tallo-planning-api/internal/core/services"
)

type ActivityHandler struct {
	activityService *services.ActivityService
}

func NewActivityHandler(activityService *services.ActivityService) *ActivityHandler {
	return &ActivityHandler{activityService: activityService}
}

// DTOs

type CreateActivityRequest struct {
	domain.Activity
	CollaboratorIDs []string `json:"collaborator_ids"`
}

type UpdateStatusRequest struct {
	Status domain.ActivityStatus `json:"status"`
	// Opcional; obrigatório na prática ao concluir sem tempo já registrado (regra no service)
	TimeExecuted *float64 `json:"time_executed"`
}

type UpdateTitleRequest struct {
	Title string `json:"title"`
}

type ReorderRequest struct {
	PersonID   string   `json:"person_id"`
	Date       string   `json:"date"` // YYYY-MM-DD
	OrderedIDs []string `json:"ordered_ids"`
}

type MoveAndReorderRequest struct {
	ActivityID string   `json:"activity_id"`
	TargetDate string   `json:"target_date"` // YYYY-MM-DD
	OrderedIDs []string `json:"ordered_ids"` // ordem final do dia de destino, incluindo o card movido
}

// Handlers

func (h *ActivityHandler) Create(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r)
	if !ok {
		return
	}

	var req CreateActivityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Formato de JSON inválido")
		return
	}

	created, err := h.activityService.CreateActivity(r.Context(), actor, &req.Activity, req.CollaboratorIDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *ActivityHandler) Update(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")

	var incoming domain.Activity
	if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
		writeError(w, http.StatusBadRequest, "Formato de JSON inválido")
		return
	}

	updated, err := h.activityService.UpdateActivity(r.Context(), actor, id, &incoming)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *ActivityHandler) UpdateTitle(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")

	var req UpdateTitleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Formato de JSON inválido")
		return
	}

	updated, err := h.activityService.UpdateTitle(r.Context(), actor, id, req.Title)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *ActivityHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")

	var req UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Formato de JSON inválido")
		return
	}

	updated, err := h.activityService.UpdateStatus(r.Context(), actor, id, req.Status, req.TimeExecuted)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *ActivityHandler) Delete(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")

	if err := h.activityService.DeleteActivity(r.Context(), actor, id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ActivityHandler) Clone(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")

	cloned, err := h.activityService.CloneActivity(r.Context(), actor, id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, cloned)
}

func (h *ActivityHandler) Reorder(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r)
	if !ok {
		return
	}

	var req ReorderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Formato de JSON inválido")
		return
	}

	if err := h.activityService.Reorder(r.Context(), actor, req.PersonID, req.Date, req.OrderedIDs); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Ordem atualizada"})
}

func (h *ActivityHandler) MoveAndReorder(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r)
	if !ok {
		return
	}

	var req MoveAndReorderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Formato de JSON inválido")
		return
	}

	if err := h.activityService.MoveAndReorder(r.Context(), actor, req.ActivityID, req.TargetDate, req.OrderedIDs); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Atividade movida"})
}
