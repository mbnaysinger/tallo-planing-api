package domain

import "context"

// Person são os dados de pessoa fornecidos pelo nayz-auth (fonte única de identidade).
type Person struct {
	ID         string `json:"id"`
	UserID     string `json:"user_id,omitempty"`
	Name       string `json:"name"`
	Identifier string `json:"identifier,omitempty"`
	IsActive   bool   `json:"is_active"`
}

// PersonProvider é a Porta para resolução de pessoas — implementada pelo adapter gRPC.
// Mantém o core independente do transporte (hexagonal).
type PersonProvider interface {
	GetPersonsByIDs(ctx context.Context, ids []string) ([]Person, error)
}
