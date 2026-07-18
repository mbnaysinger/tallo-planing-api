package domain

import "time"

type ActivityStatus string
type ActivityType string

const (
	ActivityStatusPlanned ActivityStatus = "planejada"
	ActivityStatusDone    ActivityStatus = "concluida"
	ActivityStatusNotDone ActivityStatus = "nao_realizada"
)

const (
	ActivityTypeProject        ActivityType = "Projeto"
	ActivityTypeImprovement    ActivityType = "Melhoria"
	ActivityTypeSupport        ActivityType = "Sustentação"
	ActivityTypeAdministrative ActivityType = "Administrativo"
	ActivityTypeTraining       ActivityType = "Capacitação"
)

type Activity struct {
	ID           string         `json:"id" db:"id"`
	Title        string         `json:"title" db:"title"`
	Date         string         `json:"date" db:"date"` // YYYY-MM-DD
	Week         string         `json:"week" db:"week"` // e.g. "2023-W42"
	PersonID     string         `json:"person_id" db:"person_id"` // Reference to nayz-auth person
	Type         ActivityType   `json:"type" db:"type"`
	IsDeviation  bool           `json:"is_deviation" db:"is_deviation"`
	ProjectID    *string        `json:"project_id" db:"project_id"`
	Description  *string        `json:"description" db:"description"` // Markdown livre, sem limite

	TimePlanned  float64        `json:"time_planned" db:"time_planned"`
	TimeExecuted float64        `json:"time_executed" db:"time_executed"`
	Status       ActivityStatus `json:"status" db:"status"`
	Position     int            `json:"position" db:"position"`
	CreatedAt    time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at" db:"updated_at"`
}
