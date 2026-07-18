package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
)

var (
	ErrInvalidActivity  = errors.New("invalid activity data")
	ErrActivityNotFound = errors.New("activity not found")
	ErrForbidden        = errors.New("você não tem permissão para esta operação")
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
	if a.TimePlanned < 0 || a.TimeExecuted < 0 {
		return fmt.Errorf("%w: Os tempos planejado e executado não podem ser negativos", ErrInvalidActivity)
	}
	return nil
}

// prepareForDay deriva a semana da data no servidor e posiciona o card no fim do dia
func (s *ActivityService) prepareForDay(ctx context.Context, a *domain.Activity) error {
	week, err := domain.WeekFromDate(a.Date)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidActivity, err.Error())
	}
	a.Week = week

	maxPos, err := s.activityRepo.MaxPosition(ctx, a.PersonID, a.Date)
	if err != nil {
		return err
	}
	a.Position = maxPos + 1
	return nil
}

// CreateActivity cria a atividade principal e réplicas para colaboradores em uma única transação.
// USER cria apenas na própria raia e não replica para colaboradores.
func (s *ActivityService) CreateActivity(ctx context.Context, actor domain.Actor, activity *domain.Activity, collaboratorIDs []string) ([]*domain.Activity, error) {
	if !actor.IsAdmin {
		if len(collaboratorIDs) > 0 {
			return nil, fmt.Errorf("%w: apenas administradores podem replicar atividades para colaboradores", ErrForbidden)
		}
		if activity.PersonID == "" {
			activity.PersonID = actor.PersonID
		}
		if !actor.CanActOn(activity.PersonID) {
			return nil, fmt.Errorf("%w: você só pode criar atividades para si", ErrForbidden)
		}
	}

	// Desvio de planejamento zera o tempo planejado (regra do monolito)
	if activity.IsDeviation {
		activity.TimePlanned = 0
	}
	if activity.Status == "" {
		activity.Status = domain.ActivityStatusPlanned
	}

	if err := s.validateActivityData(activity); err != nil {
		return nil, err
	}
	if err := s.prepareForDay(ctx, activity); err != nil {
		return nil, err
	}

	batch := []*domain.Activity{activity}
	for _, colabID := range collaboratorIDs {
		colabActivity := *activity
		colabActivity.ID = ""
		colabActivity.PersonID = colabID

		if err := s.validateActivityData(&colabActivity); err != nil {
			return nil, err
		}
		if err := s.prepareForDay(ctx, &colabActivity); err != nil {
			return nil, err
		}
		batch = append(batch, &colabActivity)
	}

	if err := s.activityRepo.CreateBatch(ctx, batch); err != nil {
		return nil, err
	}
	return batch, nil
}

// UpdateActivity aplica as regras de edição por perfil:
// ADMIN edita tudo; USER edita apenas as próprias atividades, mantém tipo/projeto/pessoa
// read-only e só muda a data dentro da própria semana (equivalente ao move por DnD).
func (s *ActivityService) UpdateActivity(ctx context.Context, actor domain.Actor, id string, incoming *domain.Activity) (*domain.Activity, error) {
	existing, err := s.activityRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrActivityNotFound
	}
	if !actor.CanActOn(existing.PersonID) {
		return nil, fmt.Errorf("%w: a atividade pertence a outra pessoa", ErrForbidden)
	}

	if !actor.IsAdmin {
		// Campos read-only para USER: preserva os valores existentes
		incoming.PersonID = existing.PersonID
		incoming.Type = existing.Type
		incoming.ProjectID = existing.ProjectID

		if incoming.Date != existing.Date {
			same, err := domain.SameWeek(incoming.Date, existing.Date)
			if err != nil {
				return nil, fmt.Errorf("%w: %s", ErrInvalidActivity, err.Error())
			}
			if !same {
				return nil, fmt.Errorf("%w: você só pode mover atividades dentro da própria semana de trabalho", ErrForbidden)
			}
		}
	}

	if incoming.IsDeviation {
		incoming.TimePlanned = 0
	}

	if err := s.validateActivityData(incoming); err != nil {
		return nil, err
	}

	incoming.ID = id
	if incoming.Date != existing.Date {
		// Mudou de dia: recalcula semana e vai para o fim do dia de destino
		if err := s.prepareForDay(ctx, incoming); err != nil {
			return nil, err
		}
	} else {
		incoming.Week = existing.Week
		incoming.Position = existing.Position
	}

	if err := s.activityRepo.Update(ctx, incoming); err != nil {
		return nil, err
	}
	return incoming, nil
}

func (s *ActivityService) UpdateStatus(ctx context.Context, actor domain.Actor, id string, status domain.ActivityStatus) (*domain.Activity, error) {
	switch status {
	case domain.ActivityStatusPlanned, domain.ActivityStatusDone, domain.ActivityStatusNotDone:
	default:
		return nil, fmt.Errorf("%w: status inválido", ErrInvalidActivity)
	}

	existing, err := s.activityRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrActivityNotFound
	}
	if !actor.CanActOn(existing.PersonID) {
		return nil, fmt.Errorf("%w: a atividade pertence a outra pessoa", ErrForbidden)
	}

	existing.Status = status
	if err := s.activityRepo.Update(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteActivity é exclusiva do ADMIN (regramento do monolito)
func (s *ActivityService) DeleteActivity(ctx context.Context, actor domain.Actor, id string) error {
	if !actor.IsAdmin {
		return fmt.Errorf("%w: apenas administradores podem excluir atividades", ErrForbidden)
	}
	existing, err := s.activityRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrActivityNotFound
	}
	return s.activityRepo.Delete(ctx, id)
}

// CloneActivity é exclusiva do ADMIN (regramento do monolito)
func (s *ActivityService) CloneActivity(ctx context.Context, actor domain.Actor, id string) (*domain.Activity, error) {
	if !actor.IsAdmin {
		return nil, fmt.Errorf("%w: apenas administradores podem clonar atividades", ErrForbidden)
	}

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

	if err := s.prepareForDay(ctx, &cloned); err != nil {
		return nil, err
	}
	if err := s.activityRepo.Create(ctx, &cloned); err != nil {
		return nil, err
	}
	return &cloned, nil
}

// Reorder regrava a ordem dos cards de um dia da raia (mesma pessoa, mesmo dia)
func (s *ActivityService) Reorder(ctx context.Context, actor domain.Actor, personID string, date string, orderedIDs []string) error {
	if !actor.CanActOn(personID) {
		return fmt.Errorf("%w: você só pode reordenar a própria raia", ErrForbidden)
	}
	if len(orderedIDs) == 0 {
		return fmt.Errorf("%w: a lista ordenada de atividades é obrigatória", ErrInvalidActivity)
	}
	return s.activityRepo.ReorderDay(ctx, personID, date, orderedIDs)
}

// MoveAndReorder move um card para outro dia da mesma raia e regrava a ordem do dia de destino.
// USER só move dentro da própria semana; a troca de pessoa nunca ocorre por aqui.
func (s *ActivityService) MoveAndReorder(ctx context.Context, actor domain.Actor, activityID string, targetDate string, orderedIDs []string) error {
	activity, err := s.activityRepo.FindByID(ctx, activityID)
	if err != nil {
		return err
	}
	if activity == nil {
		return ErrActivityNotFound
	}
	if !actor.CanActOn(activity.PersonID) {
		return fmt.Errorf("%w: a atividade pertence a outra pessoa", ErrForbidden)
	}
	if len(orderedIDs) == 0 {
		return fmt.Errorf("%w: a lista ordenada do dia de destino é obrigatória", ErrInvalidActivity)
	}

	if !actor.IsAdmin {
		same, err := domain.SameWeek(targetDate, activity.Date)
		if err != nil {
			return fmt.Errorf("%w: %s", ErrInvalidActivity, err.Error())
		}
		if !same {
			return fmt.Errorf("%w: você só pode mover atividades dentro da própria semana de trabalho", ErrForbidden)
		}
	}

	targetWeek, err := domain.WeekFromDate(targetDate)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidActivity, err.Error())
	}

	return s.activityRepo.MoveAndReorder(ctx, activityID, activity.PersonID, targetDate, targetWeek, orderedIDs)
}
