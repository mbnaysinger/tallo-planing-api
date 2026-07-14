package repositories

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
)

type PostgresProjectRepository struct {
	db *sqlx.DB
}

func NewPostgresProjectRepository(db *sqlx.DB) *PostgresProjectRepository {
	return &PostgresProjectRepository{db: db}
}

func (r *PostgresProjectRepository) Create(ctx context.Context, p *domain.Project) error {
	query := `
		INSERT INTO projects (abbreviation, name, description, entity, documentation_url, responsible_id, phase, status, start_date, expected_end_date, actual_end_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at`

	err := r.db.QueryRowContext(ctx, query,
		p.Abbreviation, p.Name, p.Description, p.Entity, p.DocumentationURL, p.ResponsibleID, p.Phase, p.Status, p.StartDate, p.ExpectedEndDate, p.ActualEndDate,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)

	return err
}

func (r *PostgresProjectRepository) FindByID(ctx context.Context, id string) (*domain.Project, error) {
	var p domain.Project
	query := `SELECT * FROM projects WHERE id = $1`
	err := r.db.GetContext(ctx, &p, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *PostgresProjectRepository) FindAll(ctx context.Context) ([]*domain.Project, error) {
	var projects []*domain.Project
	query := `SELECT * FROM projects ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &projects, query)
	return projects, err
}

func (r *PostgresProjectRepository) Update(ctx context.Context, p *domain.Project) error {
	query := `
		UPDATE projects
		SET abbreviation = $1, name = $2, description = $3, entity = $4, documentation_url = $5,
		    responsible_id = $6, phase = $7, status = $8, start_date = $9, expected_end_date = $10, actual_end_date = $11, updated_at = $12
		WHERE id = $13`

	p.UpdatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, query,
		p.Abbreviation, p.Name, p.Description, p.Entity, p.DocumentationURL, p.ResponsibleID, p.Phase, p.Status, p.StartDate, p.ExpectedEndDate, p.ActualEndDate, p.UpdatedAt, p.ID,
	)
	return err
}

func (r *PostgresProjectRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM projects WHERE id = $1`, id)
	return err
}
