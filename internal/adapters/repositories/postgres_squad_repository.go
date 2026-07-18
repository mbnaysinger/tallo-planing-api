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

type PostgresSquadRepository struct {
	db *sqlx.DB
}

func NewPostgresSquadRepository(db *sqlx.DB) *PostgresSquadRepository {
	return &PostgresSquadRepository{db: db}
}

func (r *PostgresSquadRepository) Create(ctx context.Context, squad *domain.Squad) error {
	query := `INSERT INTO squads (name, is_active) VALUES ($1, $2) RETURNING id, created_at, updated_at`
	return r.db.QueryRowxContext(ctx, query, squad.Name, squad.IsActive).
		Scan(&squad.ID, &squad.CreatedAt, &squad.UpdatedAt)
}

func (r *PostgresSquadRepository) FindByID(ctx context.Context, id string) (*domain.Squad, error) {
	var squad domain.Squad
	query := `SELECT id, name, is_active, created_at, updated_at FROM squads WHERE id = $1`
	err := r.db.GetContext(ctx, &squad, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if err := r.loadMembers(ctx, &squad); err != nil {
		return nil, err
	}
	return &squad, nil
}

func (r *PostgresSquadRepository) FindAll(ctx context.Context) ([]*domain.Squad, error) {
	var squads []*domain.Squad
	query := `SELECT id, name, is_active, created_at, updated_at FROM squads ORDER BY name ASC`
	if err := r.db.SelectContext(ctx, &squads, query); err != nil {
		return nil, err
	}
	if len(squads) == 0 {
		return squads, nil
	}

	// Carrega todos os membros em uma única consulta e distribui por squad
	type memberRow struct {
		SquadID  string `db:"squad_id"`
		PersonID string `db:"person_id"`
	}
	var rows []memberRow
	if err := r.db.SelectContext(ctx, &rows, `SELECT squad_id, person_id FROM squad_members`); err != nil {
		return nil, err
	}
	membersBySquad := make(map[string][]string)
	for _, row := range rows {
		membersBySquad[row.SquadID] = append(membersBySquad[row.SquadID], row.PersonID)
	}
	for _, squad := range squads {
		squad.MemberIDs = membersBySquad[squad.ID]
		if squad.MemberIDs == nil {
			squad.MemberIDs = []string{}
		}
	}
	return squads, nil
}

func (r *PostgresSquadRepository) loadMembers(ctx context.Context, squad *domain.Squad) error {
	memberIDs := []string{}
	err := r.db.SelectContext(ctx, &memberIDs, `SELECT person_id FROM squad_members WHERE squad_id = $1`, squad.ID)
	squad.MemberIDs = memberIDs
	return err
}

func (r *PostgresSquadRepository) Update(ctx context.Context, squad *domain.Squad) error {
	query := `UPDATE squads SET name = $1, is_active = $2, updated_at = $3 WHERE id = $4`
	squad.UpdatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, query, squad.Name, squad.IsActive, squad.UpdatedAt, squad.ID)
	return err
}

func (r *PostgresSquadRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM squads WHERE id = $1`, id)
	return err
}

func (r *PostgresSquadRepository) AddMember(ctx context.Context, squadID string, personID string) error {
	query := `INSERT INTO squad_members (squad_id, person_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	_, err := r.db.ExecContext(ctx, query, squadID, personID)
	return err
}

func (r *PostgresSquadRepository) RemoveMember(ctx context.Context, squadID string, personID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM squad_members WHERE squad_id = $1 AND person_id = $2`, squadID, personID)
	return err
}

func (r *PostgresSquadRepository) FindMemberIDs(ctx context.Context, squadIDs []string) ([]string, error) {
	memberIDs := []string{}
	if len(squadIDs) == 0 {
		err := r.db.SelectContext(ctx, &memberIDs, `SELECT DISTINCT person_id FROM squad_members`)
		return memberIDs, err
	}
	err := r.db.SelectContext(ctx, &memberIDs, `SELECT DISTINCT person_id FROM squad_members WHERE squad_id = ANY($1)`, pq.Array(squadIDs))
	return memberIDs, err
}
