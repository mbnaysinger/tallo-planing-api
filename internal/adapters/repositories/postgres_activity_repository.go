package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
)

// activityColumns centraliza a projeção: date é convertida para texto YYYY-MM-DD
// (o domínio trabalha com string) e evitamos SELECT * frágil a mudanças de schema.
const activityColumns = `id, title, to_char(date, 'YYYY-MM-DD') AS date, week, person_id, type, is_deviation,
	project_id, description, time_planned, time_executed, status, position, created_at, updated_at`

type PostgresActivityRepository struct {
	db *sqlx.DB
}

func NewPostgresActivityRepository(db *sqlx.DB) *PostgresActivityRepository {
	return &PostgresActivityRepository{db: db}
}

func (r *PostgresActivityRepository) Create(ctx context.Context, a *domain.Activity) error {
	return r.createTx(ctx, r.db, a)
}

// createTx aceita tanto *sqlx.DB quanto *sqlx.Tx (ambos implementam ExtContext)
func (r *PostgresActivityRepository) createTx(ctx context.Context, ext sqlx.ExtContext, a *domain.Activity) error {
	query := `
		INSERT INTO activities (title, date, week, person_id, type, is_deviation, project_id, description, time_planned, time_executed, status, position)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at, updated_at`

	return ext.QueryRowxContext(ctx, query,
		a.Title, a.Date, a.Week, a.PersonID, a.Type, a.IsDeviation, a.ProjectID, a.Description, a.TimePlanned, a.TimeExecuted, a.Status, a.Position,
	).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
}

func (r *PostgresActivityRepository) CreateBatch(ctx context.Context, activities []*domain.Activity) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, a := range activities {
		if err := r.createTx(ctx, tx, a); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *PostgresActivityRepository) FindByID(ctx context.Context, id string) (*domain.Activity, error) {
	var a domain.Activity
	query := fmt.Sprintf(`SELECT %s FROM activities WHERE id = $1`, activityColumns)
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
	query := fmt.Sprintf(`SELECT %s FROM activities WHERE person_id = $1 AND week = $2 ORDER BY date ASC, position ASC`, activityColumns)
	err := r.db.SelectContext(ctx, &activities, query, personID, week)
	return activities, err
}

func (r *PostgresActivityRepository) FindByWeek(ctx context.Context, week string, personIDs []string) ([]*domain.Activity, error) {
	var activities []*domain.Activity
	if len(personIDs) == 0 {
		query := fmt.Sprintf(`SELECT %s FROM activities WHERE week = $1 ORDER BY person_id, date ASC, position ASC`, activityColumns)
		err := r.db.SelectContext(ctx, &activities, query, week)
		return activities, err
	}
	query := fmt.Sprintf(`SELECT %s FROM activities WHERE week = $1 AND person_id = ANY($2) ORDER BY person_id, date ASC, position ASC`, activityColumns)
	err := r.db.SelectContext(ctx, &activities, query, week, pq.Array(personIDs))
	return activities, err
}

func (r *PostgresActivityRepository) FindByProject(ctx context.Context, projectID string) ([]*domain.Activity, error) {
	var activities []*domain.Activity
	query := fmt.Sprintf(`SELECT %s FROM activities WHERE project_id = $1 ORDER BY date DESC`, activityColumns)
	err := r.db.SelectContext(ctx, &activities, query, projectID)
	return activities, err
}

func (r *PostgresActivityRepository) Update(ctx context.Context, a *domain.Activity) error {
	query := `
		UPDATE activities
		SET title = $1, date = $2, week = $3, person_id = $4, type = $5, is_deviation = $6, project_id = $7, description = $8,
		    time_planned = $9, time_executed = $10, status = $11, position = $12, updated_at = $13
		WHERE id = $14`

	a.UpdatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, query,
		a.Title, a.Date, a.Week, a.PersonID, a.Type, a.IsDeviation, a.ProjectID, a.Description, a.TimePlanned, a.TimeExecuted, a.Status, a.Position, a.UpdatedAt, a.ID,
	)
	return err
}

func (r *PostgresActivityRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM activities WHERE id = $1`, id)
	return err
}

func (r *PostgresActivityRepository) MaxPosition(ctx context.Context, personID string, date string) (int, error) {
	var max int
	query := `SELECT COALESCE(MAX(position), -1) FROM activities WHERE person_id = $1 AND date = $2`
	err := r.db.GetContext(ctx, &max, query, personID, date)
	return max, err
}

// reorderWithin regrava as positions do dia conforme a ordem dos IDs, validando
// que cada ID pertence à raia pessoa/dia. Retorna erro se algum ID for de fora.
func reorderWithin(ctx context.Context, tx *sqlx.Tx, personID string, date string, orderedIDs []string) error {
	query := `UPDATE activities SET position = $1, updated_at = NOW() WHERE id = $2 AND person_id = $3 AND date = $4`
	for i, id := range orderedIDs {
		result, err := tx.ExecContext(ctx, query, i, id, personID, date)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return fmt.Errorf("atividade %s não pertence à pessoa/dia informados", id)
		}
	}
	return nil
}

func (r *PostgresActivityRepository) ReorderDay(ctx context.Context, personID string, date string, orderedIDs []string) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := reorderWithin(ctx, tx, personID, date, orderedIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *PostgresActivityRepository) MoveAndReorder(ctx context.Context, activityID string, personID string, targetDate string, targetWeek string, orderedIDs []string) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Move o card para o dia de destino (a validação de ownership já ocorreu no service)
	moveQuery := `UPDATE activities SET date = $1, week = $2, updated_at = NOW() WHERE id = $3 AND person_id = $4`
	result, err := tx.ExecContext(ctx, moveQuery, targetDate, targetWeek, activityID, personID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("atividade %s não encontrada para a pessoa informada", activityID)
	}

	// Regrava a ordem do dia de destino (inclui o card recém-movido)
	if err := reorderWithin(ctx, tx, personID, targetDate, orderedIDs); err != nil {
		return err
	}
	return tx.Commit()
}
