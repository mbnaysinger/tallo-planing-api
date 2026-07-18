package handlers

import (
	"net/http"
	"strings"

	"github.com/mbnaysinger/tallo-planning-api/internal/core/services"
)

type BoardHandler struct {
	boardService *services.BoardService
}

func NewBoardHandler(boardService *services.BoardService) *BoardHandler {
	return &BoardHandler{boardService: boardService}
}

// splitParam interpreta parâmetros repetíveis ou separados por vírgula
// (?squad_ids=a,b ou ?squad_ids=a&squad_ids=b)
func splitParam(values []string) []string {
	var out []string
	for _, v := range values {
		for _, part := range strings.Split(v, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				out = append(out, trimmed)
			}
		}
	}
	return out
}

// Get responde GET /api/v1/board?week=2026-W29&squad_ids=&person_ids=&project_ids=
func (h *BoardHandler) Get(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r)
	if !ok {
		return
	}

	query := r.URL.Query()
	week := query.Get("week")
	squadIDs := splitParam(query["squad_ids"])
	personIDs := splitParam(query["person_ids"])
	projectIDs := splitParam(query["project_ids"])

	board, err := h.boardService.GetBoard(r.Context(), actor, week, squadIDs, personIDs, projectIDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, board)
}
