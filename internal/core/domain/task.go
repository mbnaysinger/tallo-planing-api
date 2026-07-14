package domain

import "time"

type TaskStatus string

const (
	TaskStatusNotStarted TaskStatus = "nao_iniciada"
	TaskStatusInProgress TaskStatus = "em_andamento"
	TaskStatusDone       TaskStatus = "concluida"
	TaskStatusCancelled  TaskStatus = "cancelada"
)

type Task struct {
	ID              string     `json:"id" db:"id"`
	EpicID          string     `json:"epic_id" db:"epic_id"`
	Name            string     `json:"name" db:"name"`
	Description     string     `json:"description" db:"description"`
	ExecutorIDs     []string   `json:"executor_ids" db:"executor_ids"` // Mapped to JSON/Array in DB
	Status          TaskStatus `json:"status" db:"status"`
	StartDate       *time.Time `json:"start_date" db:"start_date"`
	ExpectedEndDate *time.Time `json:"expected_end_date" db:"expected_end_date"`
	ActualEndDate   *time.Time `json:"actual_end_date" db:"actual_end_date"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
}
