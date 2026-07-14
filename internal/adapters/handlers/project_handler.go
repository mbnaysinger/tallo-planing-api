package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
)

type ProjectHandler struct {
	projectRepo domain.ProjectRepository // Can use service instead if complex logic exists
}

func NewProjectHandler(projectRepo domain.ProjectRepository) *ProjectHandler {
	return &ProjectHandler{projectRepo: projectRepo}
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	projects, err := h.projectRepo.FindAll(r.Context())
	if err != nil {
		http.Error(w, `{"error":"Erro ao listar projetos"}`, http.StatusInternalServerError)
		return
	}
	if projects == nil {
		projects = make([]*domain.Project, 0)
	}
	json.NewEncoder(w).Encode(projects)
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var p domain.Project
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, `{"error":"JSON inválido"}`, http.StatusBadRequest)
		return
	}

	err := h.projectRepo.Create(r.Context(), &p)
	if err != nil {
		http.Error(w, `{"error":"Erro ao criar projeto"}`, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}
