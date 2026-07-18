package services

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
)

var ErrInvalidBoardRequest = errors.New("invalid board request")

// Tipos de resposta do endpoint agregado GET /board — uma única carga por semana
// que serve tanto o board desktop (raias) quanto o DayView mobile.

type DayTotals struct {
	Planned  float64 `json:"planned"`
	Executed float64 `json:"executed"`
}

type BoardLane struct {
	Person     domain.Person         `json:"person"`
	Activities []*domain.Activity    `json:"activities"`
	Summary    *domain.WeeklySummary `json:"summary"`
	WeekTotals DayTotals             `json:"week_totals"`
	DayTotals  map[string]DayTotals  `json:"day_totals"` // chave: YYYY-MM-DD
}

type BoardResponse struct {
	Week  string       `json:"week"`
	Lanes []*BoardLane `json:"lanes"`
}

type BoardService struct {
	activityRepo   domain.ActivityRepository
	summaryRepo    domain.WeeklySummaryRepository
	squadRepo      domain.SquadRepository
	personProvider domain.PersonProvider
}

func NewBoardService(
	activityRepo domain.ActivityRepository,
	summaryRepo domain.WeeklySummaryRepository,
	squadRepo domain.SquadRepository,
	personProvider domain.PersonProvider,
) *BoardService {
	return &BoardService{
		activityRepo:   activityRepo,
		summaryRepo:    summaryRepo,
		squadRepo:      squadRepo,
		personProvider: personProvider,
	}
}

// GetBoard monta a carga agregada da semana: atividades + pessoas (gRPC batch) +
// resumos semanais + totais plan/exec por dia e por semana.
// USER enxerga apenas a própria raia; ADMIN filtra por squads/pessoas/projetos.
func (s *BoardService) GetBoard(ctx context.Context, actor domain.Actor, week string, squadIDs, personIDs, projectIDs []string) (*BoardResponse, error) {
	if week == "" {
		return nil, fmt.Errorf("%w: o parâmetro week é obrigatório (ex.: 2026-W29)", ErrInvalidBoardRequest)
	}

	// 1. Resolve o escopo de pessoas conforme o perfil
	scope := personIDs
	if !actor.IsAdmin {
		if actor.PersonID == "" {
			return nil, fmt.Errorf("%w: o token não possui pessoa vinculada", ErrForbidden)
		}
		scope = []string{actor.PersonID}
	} else if len(scope) == 0 && len(squadIDs) > 0 {
		members, err := s.squadRepo.FindMemberIDs(ctx, squadIDs)
		if err != nil {
			return nil, err
		}
		if len(members) == 0 {
			return &BoardResponse{Week: week, Lanes: []*BoardLane{}}, nil
		}
		scope = members
	}

	// 2. Atividades da semana em uma consulta
	activities, err := s.activityRepo.FindByWeek(ctx, week, scope)
	if err != nil {
		return nil, err
	}

	// Filtro por projeto (aplica-se apenas aos cards; a raia permanece)
	if len(projectIDs) > 0 {
		wanted := make(map[string]bool, len(projectIDs))
		for _, id := range projectIDs {
			wanted[id] = true
		}
		filtered := activities[:0]
		for _, a := range activities {
			if a.ProjectID != nil && wanted[*a.ProjectID] {
				filtered = append(filtered, a)
			}
		}
		activities = filtered
	}

	// 3. Conjunto de raias: escopo explícito, ou (visão ADMIN sem filtro)
	// pessoas com atividade na semana ∪ membros de squads
	laneIDs := scope
	if len(laneIDs) == 0 {
		seen := make(map[string]bool)
		for _, a := range activities {
			seen[a.PersonID] = true
		}
		members, err := s.squadRepo.FindMemberIDs(ctx, nil)
		if err != nil {
			return nil, err
		}
		for _, id := range members {
			seen[id] = true
		}
		for id := range seen {
			laneIDs = append(laneIDs, id)
		}
	}
	if len(laneIDs) == 0 {
		return &BoardResponse{Week: week, Lanes: []*BoardLane{}}, nil
	}

	// 4. Pessoas via gRPC em lote (fonte única: nayz-auth)
	persons, err := s.personProvider.GetPersonsByIDs(ctx, laneIDs)
	if err != nil {
		return nil, fmt.Errorf("falha ao resolver pessoas no serviço de identidade: %w", err)
	}
	personByID := make(map[string]domain.Person, len(persons))
	for _, p := range persons {
		personByID[p.ID] = p
	}

	// 5. Resumos da semana em uma consulta
	summaries, err := s.summaryRepo.FindByWeek(ctx, week, laneIDs)
	if err != nil {
		return nil, err
	}
	summaryByPerson := make(map[string]*domain.WeeklySummary, len(summaries))
	for _, sm := range summaries {
		summaryByPerson[sm.PersonID] = sm
	}

	// 6. Monta as raias com totais calculados no backend (regra única de agregação)
	laneByPerson := make(map[string]*BoardLane)
	for _, id := range laneIDs {
		person, known := personByID[id]
		if !known {
			// Pessoa removida/desconhecida no nayz-auth: raia omitida
			continue
		}
		laneByPerson[id] = &BoardLane{
			Person:     person,
			Activities: []*domain.Activity{},
			Summary:    summaryByPerson[id],
			DayTotals:  map[string]DayTotals{},
		}
	}

	for _, a := range activities {
		lane, ok := laneByPerson[a.PersonID]
		if !ok {
			continue
		}
		lane.Activities = append(lane.Activities, a)

		day := lane.DayTotals[a.Date]
		day.Planned += a.TimePlanned
		day.Executed += a.TimeExecuted
		lane.DayTotals[a.Date] = day

		lane.WeekTotals.Planned += a.TimePlanned
		lane.WeekTotals.Executed += a.TimeExecuted
	}

	lanes := make([]*BoardLane, 0, len(laneByPerson))
	for _, lane := range laneByPerson {
		lanes = append(lanes, lane)
	}
	sort.Slice(lanes, func(i, j int) bool {
		return lanes[i].Person.Name < lanes[j].Person.Name
	})

	return &BoardResponse{Week: week, Lanes: lanes}, nil
}
