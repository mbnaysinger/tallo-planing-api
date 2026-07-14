package services

import (
	"context"

	"github.com/mbnaysinger/tallo-planning-api/internal/adapters/grpcclient"
	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
)

type WeeklyAllocationService struct {
	activityRepo domain.ActivityRepository
	projectRepo  domain.ProjectRepository
	authClient   *grpcclient.NayzAuthClient // gRPC Client para buscar pessoas
}

func NewWeeklyAllocationService(activityRepo domain.ActivityRepository, projectRepo domain.ProjectRepository, authClient *grpcclient.NayzAuthClient) *WeeklyAllocationService {
	return &WeeklyAllocationService{
		activityRepo: activityRepo,
		projectRepo:  projectRepo,
		authClient:   authClient,
	}
}

// GetWeeklyAllocation coordena a busca de Atividades, Projetos e enriquece com as Pessoas do gRPC
func (s *WeeklyAllocationService) GetWeeklyAllocation(ctx context.Context, week string, personIDs []string) (interface{}, error) {
	// 1. Busca Atividades (A query no backend agora filtrará pelo banco. Se tivermos personIDs, iteramos, senão pegamos todas da semana.
	// Para simplificar no momento, iteraremos ou faremos um método FindByWeek no repo no futuro).

	// TODO: Esta é a orquestração principal que consome o gRPC.
	// Vamos refinar a busca no repositório de atividades para permitir filtro por semana e IN (person_ids).

	return nil, nil
}
