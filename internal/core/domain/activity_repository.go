package domain

import "context"

type ActivityRepository interface {
	Create(ctx context.Context, activity *Activity) error
	FindByID(ctx context.Context, id string) (*Activity, error)
	FindByPersonAndWeek(ctx context.Context, personID string, week string) ([]*Activity, error)
	FindByProject(ctx context.Context, projectID string) ([]*Activity, error)
	Update(ctx context.Context, activity *Activity) error
	Delete(ctx context.Context, id string) error
}
