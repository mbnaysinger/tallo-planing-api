package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
)

type PostgresActivityRepository struct {
	db *sqlx.DB
}

func NewPostgresActivityRepository(db *sqlx.DB) *PostgresActivityRepository {
	return &PostgresActivityRepository{db: db}
}

func (r *PostgresActivityRepository) Create(ctx context.Context, a *domain.Activity) error {
	query := `
		INSERT INTO activities (title, date, week, person_id, type, is_deviation, project_id, jira_desc, time_planned, time_executed, status, position)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at, updated_at`

	err := r.db.QueryRowContext(ctx, query,
		a.Title, a.Date, a.Week, a.PersonID, a.Type, a.IsDeviation, a.ProjectID, a.JiraDesc, a.TimePlanned, a.TimeExecuted, a.Status, a.Position,
	).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)

	return err
}

func (r *PostgresActivityRepository) FindByID(ctx context.Context, id string) (*domain.Activity, error) {
	var a domain.Activity
	query := `SELECT * FROM activities WHERE id = $1`
	err := r.db.GetContext(ctx, &a, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *PostgresActivityRepository) FindByPersonAndWeek(ctx context.Context, personID string, week string) ([]*domain.Activity, error) {
	var activities []*domain.Activity
	query := `SELECT * FROM activities WHERE person_id = $1 AND week = $2 ORDER BY position ASC`
	err := r.db.SelectContext(ctx, &activities, query, personID, week)
	return activities, err
}

func (r *PostgresActivityRepository) FindByProject(ctx context.Context, projectID string) ([]*domain.Activity, error) {
	var activities []*domain.Activity
	query := `SELECT * FROM activities WHERE project_id = $1 ORDER BY date DESC`
	err := r.db.SelectContext(ctx, &activities, query, projectID)
	return activities, err
}

func (r *PostgresActivityRepository) Update(ctx context.Context, a *domain.Activity) error {
	query := `
		UPDATE activities
		SET title = $1, date = $2, week = $3, person_id = $4, type = $5, is_deviation = $6, project_id = $7, jira_desc = $8,
		    time_planned = $9, time_executed = $10, status = $11, position = $12, updated_at = $13
		WHERE id = $14`

	a.UpdatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, query,
		a.Title, a.Date, a.Week, a.PersonID, a.Type, a.IsDeviation, a.ProjectID, a.JiraDesc, a.TimePlanned, a.TimeExecuted, a.Status, a.Position, a.UpdatedAt, a.ID,
	)
	return err
}

func (r *PostgresActivityRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM activities WHERE id = $1`, id)
	return err
}
