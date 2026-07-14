package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/mbnaysinger/tallo-planing-api/internal/core/domain"
)

var (
	ErrInvalidActivity = errors.New("invalid activity data")
	ErrActivityNotFound = errors.New("activity not found")
)

type ActivityService struct {
	activityRepo domain.ActivityRepository
	projectRepo  domain.ProjectRepository
}

func NewActivityService(activityRepo domain.ActivityRepository, projectRepo domain.ProjectRepository) *ActivityService {
	return &ActivityService{
		activityRepo: activityRepo,
		projectRepo:  projectRepo,
	}
}

func (s *ActivityService) validateActivityData(a *domain.Activity) error {
	if len(strings.TrimSpace(a.Title)) < 3 {
		return fmt.Errorf("%w: O título da atividade é obrigatório e deve ter pelo menos 3 caracteres", ErrInvalidActivity)
	}
	if a.Date == "" {
		return fmt.Errorf("%w: A data da atividade é obrigatória", ErrInvalidActivity)
	}
	if a.PersonID == "" {
		return fmt.Errorf("%w: A pessoa responsável pela atividade é obrigatória", ErrInvalidActivity)
	}
	if a.Type == domain.ActivityTypeProject && (a.ProjectID == nil || *a.ProjectID == "") {
		return fmt.Errorf("%w: Um projeto deve ser selecionado para atividades do tipo 'Projeto'", ErrInvalidActivity)
	}
	if a.TimeExecuted < 0 {
		return fmt.Errorf("%w: O tempo executado não pode ser negativo", ErrInvalidActivity)
	}
	return nil
}

func (s *ActivityService) CreateActivity(ctx context.Context, activity *domain.Activity, collaboratorIDs []string) ([]*domain.Activity, error) {
	if err := s.validateActivityData(activity); err != nil {
		return nil, err
	}

	createdActivities := make([]*domain.Activity, 0)

	// Cria a principal
	err := s.activityRepo.Create(ctx, activity)
	if err != nil {
		return nil, err
	}
	createdActivities = append(createdActivities, activity)

	// Cria para colaboradores (se houver)
	for _, colabID := range collaboratorIDs {
		colabActivity := *activity // copia rasa
		colabActivity.ID = ""      // limpa ID para gerar novo
		colabActivity.PersonID = colabID
		
		if err := s.validateActivityData(&colabActivity); err != nil {
			return nil, err
		}
		if err := s.activityRepo.Create(ctx, &colabActivity); err != nil {
			return nil, err
		}
		createdActivities = append(createdActivities, &colabActivity)
	}

	return createdActivities, nil
}

func (s *ActivityService) UpdateActivity(ctx context.Context, id string, activity *domain.Activity) (*domain.Activity, error) {
	if err := s.validateActivityData(activity); err != nil {
		return nil, err
	}

	existing, err := s.activityRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrActivityNotFound
	}

	activity.ID = id
	if err := s.activityRepo.Update(ctx, activity); err != nil {
		return nil, err
	}

	return activity, nil
}

func (s *ActivityService) UpdateStatus(ctx context.Context, id string, status domain.ActivityStatus) error {
	existing, err := s.activityRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrActivityNotFound
	}

	existing.Status = status
	return s.activityRepo.Update(ctx, existing)
}

func (s *ActivityService) DeleteActivity(ctx context.Context, id string) error {
	return s.activityRepo.Delete(ctx, id)
}

func (s *ActivityService) CloneActivity(ctx context.Context, id string) (*domain.Activity, error) {
	original, err := s.activityRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if original == nil {
		return nil, ErrActivityNotFound
	}

	cloned := *original
	cloned.ID = ""
	cloned.Title = original.Title + " (Cópia)"
	cloned.Status = domain.ActivityStatusPlanned

	if err := s.activityRepo.Create(ctx, &cloned); err != nil {
		return nil, err
	}

	return &cloned, nil
}
