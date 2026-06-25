package model

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type OccurrenceStatus string

const (
	StatusPending   OccurrenceStatus = "pending"
	StatusCompleted OccurrenceStatus = "completed"
	StatusCancelled OccurrenceStatus = "cancelled"
)

type TaskOccurrence struct {
	ID            pgtype.UUID      `json:"id" db:"id"`
	TaskID        pgtype.UUID      `json:"task_id" db:"task_id"`
	ScheduledDate time.Time        `json:"scheduled_date" db:"scheduled_date"`
	Status        OccurrenceStatus `json:"status" db:"status"`
	Notes         string           `json:"notes" db:"notes"`
	IsException   bool             `json:"is_exception" db:"is_exception"`
	ExceptionDate *time.Time       `json:"exception_date,omitempty" db:"exception_date"`
	CreatedAt     time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at" db:"updated_at"`
}
