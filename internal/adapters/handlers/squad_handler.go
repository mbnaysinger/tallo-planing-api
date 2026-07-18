package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/mbnaysinger/tallo-planning-api/internal/core/services"
)

type SquadHandler struct {
	squadService *services.SquadService
}

func NewSquadHandler(squadService *services.SquadService) *SquadHandler {
	return &SquadHandler{squadService: squadService}
}

type SquadRequest struct {
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

type SquadMemberRequest struct {
	PersonID string `json:"person_id"`
}

func (h *SquadHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req SquadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Formato de JSON inválido")
		return
	}

	squad, err := h.squadService.CreateSquad(r.Context(), req.Name)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, squad)
}

func (h *SquadHandler) List(w http.ResponseWriter, r *http.Request) {
	squads, err := h.squadService.ListSquads(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, squads)
}

func (h *SquadHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req SquadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Formato de JSON inválido")
		return
	}

	squad, err := h.squadService.UpdateSquad(r.Context(), id, req.Name, req.IsActive)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, squad)
}

func (h *SquadHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.squadService.DeleteSquad(r.Context(), r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *SquadHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	var req SquadMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Formato de JSON inválido")
		return
	}

	if err := h.squadService.AddMember(r.Context(), r.PathValue("id"), req.PersonID); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"message": "Membro adicionado"})
}

func (h *SquadHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	if err := h.squadService.RemoveMember(r.Context(), r.PathValue("id"), r.PathValue("person_id")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
