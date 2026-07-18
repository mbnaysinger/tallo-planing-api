package grpcclient

import (
	"context"

	"github.com/mbnaysinger/tallo-planning-api/internal/core/domain"
)

// PersonProvider adapta o NayzAuthClient à Porta domain.PersonProvider,
// mantendo o core desacoplado do gRPC.
type PersonProvider struct {
	client *NayzAuthClient
}

func NewPersonProvider(client *NayzAuthClient) *PersonProvider {
	return &PersonProvider{client: client}
}

func (p *PersonProvider) GetPersonsByIDs(ctx context.Context, ids []string) ([]domain.Person, error) {
	if len(ids) == 0 {
		return []domain.Person{}, nil
	}

	pbPersons, err := p.client.GetPersonsByIds(ctx, ids)
	if err != nil {
		return nil, err
	}

	persons := make([]domain.Person, 0, len(pbPersons))
	for _, pb := range pbPersons {
		persons = append(persons, domain.Person{
			ID:         pb.Id,
			UserID:     pb.UserId,
			Name:       pb.Name,
			Identifier: pb.Identifier,
			IsActive:   pb.IsActive,
		})
	}
	return persons, nil
}
