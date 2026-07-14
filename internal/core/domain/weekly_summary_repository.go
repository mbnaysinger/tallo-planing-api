package domain

import "context"

type WeeklySummaryRepository interface {
	Create(ctx context.Context, summary *WeeklySummary) error
	FindByPersonAndWeek(ctx context.Context, personID string, week string) (*WeeklySummary, error)
	Update(ctx context.Context, summary *WeeklySummary) error
}
