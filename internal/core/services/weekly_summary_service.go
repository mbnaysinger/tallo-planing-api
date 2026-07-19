package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
)

type WeeklySummaryService struct {
	summaryRepo domain.WeeklySummaryRepository
}

func NewWeeklySummaryService(summaryRepo domain.WeeklySummaryRepository) *WeeklySummaryService {
	return &WeeklySummaryService{summaryRepo: summaryRepo}
}

// GetByWeek retorna os resumos da semana em uma única consulta (sem N+1)
func (s *WeeklySummaryService) GetByWeek(ctx context.Context, week string, personIDs []string) ([]*domain.WeeklySummary, error) {
	summaries, err := s.summaryRepo.FindByWeek(ctx, week, personIDs)
	if err != nil {
		return nil, err
	}
	if summaries == nil {
		summaries = []*domain.WeeklySummary{}
	}
	return summaries, nil
}

// SaveSummary faz upsert do resumo da semana: ADMIN para qualquer pessoa;
// USER-FULL apenas para a própria semana.
func (s *WeeklySummaryService) SaveSummary(ctx context.Context, actor domain.Actor, summary *domain.WeeklySummary) (*domain.WeeklySummary, error) {
	if !actor.IsAdmin && !(actor.IsFullUser && summary.PersonID == actor.PersonID) {
		return nil, fmt.Errorf("%w: você não pode registrar a revisão da semana desta pessoa", ErrForbidden)
	}
	if summary.PersonID == "" || summary.Week == "" {
		return nil, fmt.Errorf("%w: person_id e week são obrigatórios", ErrInvalidBoardRequest)
	}
	if strings.TrimSpace(summary.Comment) == "" {
		return nil, fmt.Errorf("%w: o comentário é obrigatório", ErrInvalidBoardRequest)
	}

	existing, err := s.summaryRepo.FindByPersonAndWeek(ctx, summary.PersonID, summary.Week)
	if err != nil {
		return nil, err
	}

	if existing != nil {
		existing.Comment = summary.Comment
		err = s.summaryRepo.Update(ctx, existing)
		return existing, err
	}

	err = s.summaryRepo.Create(ctx, summary)
	return summary, err
}
