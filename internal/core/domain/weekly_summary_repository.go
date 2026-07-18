package domain

import "context"

type WeeklySummaryRepository interface {
	Create(ctx context.Context, summary *WeeklySummary) error
	FindByPersonAndWeek(ctx context.Context, personID string, week string) (*WeeklySummary, error)
	// FindByWeek retorna os resumos da semana em uma única consulta; personIDs vazio = todos
	FindByWeek(ctx context.Context, week string, personIDs []string) ([]*WeeklySummary, error)
	Update(ctx context.Context, summary *WeeklySummary) error
}
