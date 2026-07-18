package domain

import (
	"context"
	"time"
)

type Squad struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`

	// MemberIDs referencia pessoas do nayz-auth (sem FK cross-service)
	MemberIDs []string `json:"member_ids" db:"-"`
}

type SquadRepository interface {
	Create(ctx context.Context, squad *Squad) error
	FindByID(ctx context.Context, id string) (*Squad, error)
	FindAll(ctx context.Context) ([]*Squad, error)
	Update(ctx context.Context, squad *Squad) error
	Delete(ctx context.Context, id string) error
	AddMember(ctx context.Context, squadID string, personID string) error
	RemoveMember(ctx context.Context, squadID string, personID string) error
	// FindMemberIDs retorna os person_ids dos membros; squadIDs vazio = membros de todas as squads
	FindMemberIDs(ctx context.Context, squadIDs []string) ([]string, error)
}
