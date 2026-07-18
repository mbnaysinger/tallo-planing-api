package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/mbnaysinger/tallo-planning-api/internal/adapters/middlewares"
	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
	"github.com/mbnaysinger/tallo-planning-api/internal/core/services"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// writeServiceError mapeia erros de negócio para status HTTP sem vazar detalhes internos
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidActivity), errors.Is(err, services.ErrInvalidBoardRequest):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, services.ErrForbidden):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, services.ErrActivityNotFound), errors.Is(err, services.ErrSquadNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		slog.Error("erro interno no handler", "erro", err.Error())
		writeError(w, http.StatusInternalServerError, "Erro interno ao processar a requisição")
	}
}

// requireActor extrai o ator do contexto; responde 500 se o middleware não o injetou
func requireActor(w http.ResponseWriter, r *http.Request) (domain.Actor, bool) {
	actor, ok := middlewares.ActorFromRequest(r)
	if !ok {
		writeError(w, http.StatusInternalServerError, "Falha ao ler o contexto da requisição")
	}
	return actor, ok
}
