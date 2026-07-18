package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
)

var ErrSquadNotFound = errors.New("squad not found")

type SquadService struct {
	squadRepo domain.SquadRepository
}

func NewSquadService(squadRepo domain.SquadRepository) *SquadService {
	return &SquadService{squadRepo: squadRepo}
}

func (s *SquadService) validateName(name string) error {
	if len(strings.TrimSpace(name)) < 2 {
		return fmt.Errorf("%w: o nome da squad é obrigatório (mínimo 2 caracteres)", ErrInvalidBoardRequest)
	}
	return nil
}

func (s *SquadService) CreateSquad(ctx context.Context, name string) (*domain.Squad, error) {
	if err := s.validateName(name); err != nil {
		return nil, err
	}
	squad := &domain.Squad{Name: strings.TrimSpace(name), IsActive: true, MemberIDs: []string{}}
	if err := s.squadRepo.Create(ctx, squad); err != nil {
		return nil, err
	}
	return squad, nil
}

func (s *SquadService) ListSquads(ctx context.Context) ([]*domain.Squad, error) {
	squads, err := s.squadRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	if squads == nil {
		squads = []*domain.Squad{}
	}
	return squads, nil
}

func (s *SquadService) UpdateSquad(ctx context.Context, id string, name string, isActive bool) (*domain.Squad, error) {
	if err := s.validateName(name); err != nil {
		return nil, err
	}
	squad, err := s.squadRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if squad == nil {
		return nil, ErrSquadNotFound
	}

	squad.Name = strings.TrimSpace(name)
	squad.IsActive = isActive
	if err := s.squadRepo.Update(ctx, squad); err != nil {
		return nil, err
	}
	return squad, nil
}

func (s *SquadService) DeleteSquad(ctx context.Context, id string) error {
	squad, err := s.squadRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if squad == nil {
		return ErrSquadNotFound
	}
	return s.squadRepo.Delete(ctx, id)
}

func (s *SquadService) AddMember(ctx context.Context, squadID string, personID string) error {
	if personID == "" {
		return fmt.Errorf("%w: person_id é obrigatório", ErrInvalidBoardRequest)
	}
	squad, err := s.squadRepo.FindByID(ctx, squadID)
	if err != nil {
		return err
	}
	if squad == nil {
		return ErrSquadNotFound
	}
	return s.squadRepo.AddMember(ctx, squadID, personID)
}

func (s *SquadService) RemoveMember(ctx context.Context, squadID string, personID string) error {
	return s.squadRepo.RemoveMember(ctx, squadID, personID)
}
