package model

import (
	"time"
	"github.com/jackc/pgx/v5/pgtype"
)

type RecurrenceType string

const (
	RecurrenceNone          RecurrenceType = "none"
	RecurrenceDaily         RecurrenceType = "daily"
	RecurrenceMonthly       RecurrenceType = "monthly"
	RecurrenceSpecificDates RecurrenceType = "specific_dates"
	RecurrenceEvenOdd       RecurrenceType = "even_odd"
)

type Task struct {
	ID                     pgtype.UUID    `json:"id" db:"id"`
	UserID                 pgtype.UUID    `json:"user_id" db:"user_id"`
	Title                  string         `json:"title" db:"title"`
	Description            string         `json:"description" db:"description"`
	RecurrenceType         RecurrenceType `json:"recurrence_type" db:"recurrence_type"`
	RecurrenceInterval     int            `json:"recurrence_interval" db:"recurrence_interval"`
	RecurrenceMonthDay     int            `json:"recurrence_month_day" db:"recurrence_month_day"`
	RecurrenceSpecificDates []string       `json:"recurrence_specific_dates" db:"recurrence_specific_dates"`
	RecurrenceEvenOdd      string         `json:"recurrence_even_odd" db:"recurrence_even_odd"`
	RecurrenceStartDate    *time.Time     `json:"recurrence_start_date" db:"recurrence_start_date"`
	RecurrenceEndDate      *time.Time     `json:"recurrence_end_date" db:"recurrence_end_date"`
	CreatedAt              time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at" db:"updated_at"`
}
