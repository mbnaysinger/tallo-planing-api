package domain

import "context"

type ActivityRepository interface {
	Create(ctx context.Context, activity *Activity) error
	// CreateBatch insere todas as atividades em uma única transação (tudo ou nada)
	CreateBatch(ctx context.Context, activities []*Activity) error
	FindByID(ctx context.Context, id string) (*Activity, error)
	FindByPersonAndWeek(ctx context.Context, personID string, week string) ([]*Activity, error)
	// FindByWeek retorna as atividades da semana; personIDs vazio = todas as pessoas
	FindByWeek(ctx context.Context, week string, personIDs []string) ([]*Activity, error)
	FindByProject(ctx context.Context, projectID string) ([]*Activity, error)
	Update(ctx context.Context, activity *Activity) error
	Delete(ctx context.Context, id string) error
	// MaxPosition retorna a maior position da raia pessoa/dia (-1 se vazia)
	MaxPosition(ctx context.Context, personID string, date string) (int, error)
	// ReorderDay regrava as positions do dia conforme a ordem dos IDs, em transação.
	// Falha se algum ID não pertencer à raia pessoa/dia informada.
	ReorderDay(ctx context.Context, personID string, date string, orderedIDs []string) error
	// MoveAndReorder muda a data/semana da atividade movida e regrava as positions
	// do dia de destino conforme orderedIDs (que já inclui a atividade movida), em transação.
	MoveAndReorder(ctx context.Context, activityID string, personID string, targetDate string, targetWeek string, orderedIDs []string) error
}
