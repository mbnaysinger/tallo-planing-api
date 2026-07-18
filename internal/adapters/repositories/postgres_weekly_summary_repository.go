package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
)

type PostgresWeeklySummaryRepository struct {
	db *sqlx.DB
}

func NewPostgresWeeklySummaryRepository(db *sqlx.DB) *PostgresWeeklySummaryRepository {
	return &PostgresWeeklySummaryRepository{db: db}
}

func (r *PostgresWeeklySummaryRepository) Create(ctx context.Context, s *domain.WeeklySummary) error {
	query := `
		INSERT INTO weekly_summaries (person_id, week, comment)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at`

	err := r.db.QueryRowContext(ctx, query, s.PersonID, s.Week, s.Comment).
		Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)

	return err
}

func (r *PostgresWeeklySummaryRepository) FindByPersonAndWeek(ctx context.Context, personID string, week string) (*domain.WeeklySummary, error) {
	var s domain.WeeklySummary
	query := `SELECT * FROM weekly_summaries WHERE person_id = $1 AND week = $2`
	err := r.db.GetContext(ctx, &s, query, personID, week)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *PostgresWeeklySummaryRepository) FindByWeek(ctx context.Context, week string, personIDs []string) ([]*domain.WeeklySummary, error) {
	var summaries []*domain.WeeklySummary
	if len(personIDs) == 0 {
		err := r.db.SelectContext(ctx, &summaries, `SELECT * FROM weekly_summaries WHERE week = $1`, week)
		return summaries, err
	}
	err := r.db.SelectContext(ctx, &summaries, `SELECT * FROM weekly_summaries WHERE week = $1 AND person_id = ANY($2)`, week, pq.Array(personIDs))
	return summaries, err
}

func (r *PostgresWeeklySummaryRepository) Update(ctx context.Context, s *domain.WeeklySummary) error {
	query := `
		UPDATE weekly_summaries
		SET comment = $1, updated_at = $2
		WHERE id = $3`

	s.UpdatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, query, s.Comment, s.UpdatedAt, s.ID)
	return err
}
