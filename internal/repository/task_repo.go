package repository

import (
	"context"
	"errors"
	"fmt"
	"task-tracker/internal/model"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

func (r *TaskRepository) Create(ctx context.Context, task model.Task) (model.Task, error) {
	query := `
		INSERT INTO tasks (user_id, title, description, recurrence_type, recurrence_interval,
			recurrence_month_day, recurrence_specific_dates, recurrence_even_odd,
			recurrence_start_date, recurrence_end_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, user_id, title, description, recurrence_type, recurrence_interval,
			recurrence_month_day, recurrence_specific_dates, recurrence_even_odd,
			recurrence_start_date, recurrence_end_date, created_at, updated_at
	`
	var result model.Task
	var startDate, endDate *time.Time
	if task.RecurrenceStartDate != nil {
		startDate = task.RecurrenceStartDate
	}
	if task.RecurrenceEndDate != nil {
		endDate = task.RecurrenceEndDate
	}
	// Для jsonb поля используем pgtype.TextArray или []string с кастомным типом
	// В упрощенном варианте передадим как json-строку, но можем создать кастомный тип
	err := r.pool.QueryRow(ctx, query,
		task.UserID,
		task.Title,
		task.Description,
		task.RecurrenceType,
		task.RecurrenceInterval,
		task.RecurrenceMonthDay,
		task.RecurrenceSpecificDates, // pgx автоматически сериализует []string в jsonb при использовании pgtype?
		task.RecurrenceEvenOdd,
		startDate,
		endDate,
	).Scan(
		&result.ID,
		&result.UserID,
		&result.Title,
		&result.Description,
		&result.RecurrenceType,
		&result.RecurrenceInterval,
		&result.RecurrenceMonthDay,
		&result.RecurrenceSpecificDates,
		&result.RecurrenceEvenOdd,
		&result.RecurrenceStartDate,
		&result.RecurrenceEndDate,
		&result.CreatedAt,
		&result.UpdatedAt,
	)
	if err != nil {
		return model.Task{}, fmt.Errorf("task create: %w", err)
	}
	return result, nil
}

func (r *TaskRepository) GetByID(ctx context.Context, id string) (model.Task, error) {
	query := `SELECT id, user_id, title, description, recurrence_type, recurrence_interval,
		recurrence_month_day, recurrence_specific_dates, recurrence_even_odd,
		recurrence_start_date, recurrence_end_date, created_at, updated_at
		FROM tasks WHERE id = $1`
	var task model.Task
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&task.ID,
		&task.UserID,
		&task.Title,
		&task.Description,
		&task.RecurrenceType,
		&task.RecurrenceInterval,
		&task.RecurrenceMonthDay,
		&task.RecurrenceSpecificDates,
		&task.RecurrenceEvenOdd,
		&task.RecurrenceStartDate,
		&task.RecurrenceEndDate,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Task{}, ErrNotFound
		}
		return model.Task{}, fmt.Errorf("task get by id: %w", err)
	}
	return task, nil
}

func (r *TaskRepository) Update(ctx context.Context, task model.Task) error {
	query := `
		UPDATE tasks SET title=$1, description=$2, recurrence_type=$3, recurrence_interval=$4,
			recurrence_month_day=$5, recurrence_specific_dates=$6, recurrence_even_odd=$7,
			recurrence_start_date=$8, recurrence_end_date=$9, updated_at=NOW()
		WHERE id=$10
	`
	_, err := r.pool.Exec(ctx, query,
		task.Title,
		task.Description,
		task.RecurrenceType,
		task.RecurrenceInterval,
		task.RecurrenceMonthDay,
		task.RecurrenceSpecificDates,
		task.RecurrenceEvenOdd,
		task.RecurrenceStartDate,
		task.RecurrenceEndDate,
		task.ID,
	)
	return err
}

func (r *TaskRepository) Delete(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM tasks WHERE id=$1`, id)
	return err
}

func (r *TaskRepository) ListByUser(ctx context.Context, userID pgtype.UUID) ([]model.Task, error) {
	query := `SELECT id, user_id, title, description, recurrence_type, recurrence_interval,
		recurrence_month_day, recurrence_specific_dates, recurrence_even_odd,
		recurrence_start_date, recurrence_end_date, created_at, updated_at
		FROM tasks WHERE user_id = $1`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []model.Task
	for rows.Next() {
		var t model.Task
		err := rows.Scan(
			&t.ID, &t.UserID, &t.Title, &t.Description,
			&t.RecurrenceType, &t.RecurrenceInterval, &t.RecurrenceMonthDay,
			&t.RecurrenceSpecificDates, &t.RecurrenceEvenOdd,
			&t.RecurrenceStartDate, &t.RecurrenceEndDate,
			&t.CreatedAt, &t.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

var ErrNotFound = errors.New("not found")
