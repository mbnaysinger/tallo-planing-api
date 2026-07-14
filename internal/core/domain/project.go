package domain

import "time"

type ProjectPhase string
type ProjectStatus string

const (
	PhaseUpstream   ProjectPhase = "upstream"
	PhaseDownstream ProjectPhase = "downstream"
	PhaseInternal   ProjectPhase = "internal"
	PhaseCancelled  ProjectPhase = "cancelled"
)

const (
	StatusBacklog    ProjectStatus = "backlog"
	StatusInProgress ProjectStatus = "em_andamento"
	StatusDone       ProjectStatus = "concluido"
	StatusCancelled  ProjectStatus = "cancelado"
)

type Project struct {
	ID               string        `json:"id" db:"id"`
	Abbreviation     string        `json:"abbreviation" db:"abbreviation"`
	Name             string        `json:"name" db:"name"`
	Description      string        `json:"description" db:"description"`
	Entity           *string       `json:"entity" db:"entity"` // SESI, SENAI, etc.
	DocumentationURL *string       `json:"documentation_url" db:"documentation_url"`
	ResponsibleID    string        `json:"responsible_id" db:"responsible_id"` // ID from nayz-auth person
	Phase            ProjectPhase  `json:"phase" db:"phase"`
	Status           ProjectStatus `json:"status" db:"status"`
	StartDate        time.Time     `json:"start_date" db:"start_date"`
	ExpectedEndDate  *time.Time    `json:"expected_end_date" db:"expected_end_date"`
	ActualEndDate    *time.Time    `json:"actual_end_date" db:"actual_end_date"`
	CreatedAt        time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at" db:"updated_at"`
}
