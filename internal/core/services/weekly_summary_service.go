package services

import (
	"context"

	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
)

type WeeklySummaryService struct {
	summaryRepo domain.WeeklySummaryRepository
}

func NewWeeklySummaryService(summaryRepo domain.WeeklySummaryRepository) *WeeklySummaryService {
	return &WeeklySummaryService{summaryRepo: summaryRepo}
}

func (s *WeeklySummaryService) GetInitialLoadData(ctx context.Context, personIDs []string, week string) ([]*domain.WeeklySummary, error) {
	if len(personIDs) == 0 {
		return []*domain.WeeklySummary{}, nil
	}

	var results []*domain.WeeklySummary
	for _, pid := range personIDs {
		summary, err := s.summaryRepo.FindByPersonAndWeek(ctx, pid, week)
		if err != nil {
			return nil, err
		}
		if summary != nil {
			results = append(results, summary)
		}
	}
	return results, nil
}

func (s *WeeklySummaryService) SaveSummary(ctx context.Context, summary *domain.WeeklySummary) (*domain.WeeklySummary, error) {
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
