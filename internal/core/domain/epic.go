package domain

import "time"

type EpicStatus string

const (
	EpicStatusPlanned    EpicStatus = "planejado"
	EpicStatusInProgress EpicStatus = "em_andamento"
	EpicStatusDone       EpicStatus = "concluido"
	EpicStatusCancelled  EpicStatus = "cancelado"
)

type Epic struct {
	ID              string     `json:"id" db:"id"`
	ProjectID       string     `json:"project_id" db:"project_id"`
	Name            string     `json:"name" db:"name"`
	Description     string     `json:"description" db:"description"`
	Status          EpicStatus `json:"status" db:"status"`
	StartDate       time.Time  `json:"start_date" db:"start_date"`
	ExpectedEndDate *time.Time `json:"expected_end_date" db:"expected_end_date"`
	ActualEndDate   *time.Time `json:"actual_end_date" db:"actual_end_date"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
}
