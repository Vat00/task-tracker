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

type OccurrenceRepository struct {
	pool *pgxpool.Pool
}

func NewOccurrenceRepository(pool *pgxpool.Pool) *OccurrenceRepository {
	return &OccurrenceRepository{pool: pool}
}

// Upsert создает или обновляет запись об экземпляре (например, меняет статус)
func (r *OccurrenceRepository) Upsert(ctx context.Context, occ model.TaskOccurrence) (model.TaskOccurrence, error) {
	query := `
		INSERT INTO task_occurrences (task_id, scheduled_date, status, notes, is_exception, exception_date)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (task_id, scheduled_date) DO UPDATE SET
			status = EXCLUDED.status,
			notes = EXCLUDED.notes,
			is_exception = EXCLUDED.is_exception,
			exception_date = EXCLUDED.exception_date,
			updated_at = NOW()
		RETURNING id, task_id, scheduled_date, status, notes, is_exception, exception_date, created_at, updated_at
	`
	var result model.TaskOccurrence
	var exceptionDate *time.Time
	if occ.ExceptionDate != nil {
		exceptionDate = occ.ExceptionDate
	}
	err := r.pool.QueryRow(ctx, query,
		occ.TaskID,
		occ.ScheduledDate,
		occ.Status,
		occ.Notes,
		occ.IsException,
		exceptionDate,
	).Scan(
		&result.ID,
		&result.TaskID,
		&result.ScheduledDate,
		&result.Status,
		&result.Notes,
		&result.IsException,
		&result.ExceptionDate,
		&result.CreatedAt,
		&result.UpdatedAt,
	)
	if err != nil {
		return model.TaskOccurrence{}, fmt.Errorf("upsert occurrence: %w", err)
	}
	return result, nil
}

// GetByTaskAndDate возвращает конкретный экземпляр
func (r *OccurrenceRepository) GetByTaskAndDate(ctx context.Context, taskID, date string) (model.TaskOccurrence, error) {
	query := `
		SELECT id, task_id, scheduled_date, status, notes, is_exception, exception_date, created_at, updated_at
		FROM task_occurrences
		WHERE task_id = $1 AND scheduled_date = $2
	`
	var occ model.TaskOccurrence
	var exceptionDate *time.Time
	err := r.pool.QueryRow(ctx, query, taskID, date).Scan(
		&occ.ID, &occ.TaskID, &occ.ScheduledDate, &occ.Status, &occ.Notes,
		&occ.IsException, &exceptionDate, &occ.CreatedAt, &occ.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.TaskOccurrence{}, ErrNotFound
		}
		return model.TaskOccurrence{}, err
	}
	if exceptionDate != nil {
		occ.ExceptionDate = exceptionDate
	}
	return occ, nil
}

// GetByTaskAndDateRange возвращает все экземпляры задачи в диапазоне дат
func (r *OccurrenceRepository) GetByTaskAndDateRange(ctx context.Context, taskID pgtype.UUID, start, end time.Time) ([]model.TaskOccurrence, error) {
	query := `
		SELECT id, task_id, scheduled_date, status, notes, is_exception, exception_date, created_at, updated_at
		FROM task_occurrences
		WHERE task_id = $1 AND scheduled_date BETWEEN $2 AND $3
		ORDER BY scheduled_date
	`
	rows, err := r.pool.Query(ctx, query, taskID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var occs []model.TaskOccurrence
	for rows.Next() {
		var occ model.TaskOccurrence
		var exceptionDate *time.Time
		err := rows.Scan(
			&occ.ID, &occ.TaskID, &occ.ScheduledDate, &occ.Status, &occ.Notes,
			&occ.IsException, &exceptionDate, &occ.CreatedAt, &occ.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if exceptionDate != nil {
			occ.ExceptionDate = exceptionDate
		}
		occs = append(occs, occ)
	}
	return occs, nil
}

// GetMapByTaskAndDates возвращает map[дата]экземпляр для быстрой сверки
func (r *OccurrenceRepository) GetMapByTaskAndDates(ctx context.Context, taskID pgtype.UUID, dates []time.Time) (map[string]model.TaskOccurrence, error) {
	if len(dates) == 0 {
		return map[string]model.TaskOccurrence{}, nil
	}
	// Преобразуем даты в строки для SQL
	dateStrs := make([]string, len(dates))
	for i, d := range dates {
		dateStrs[i] = d.Format("2006-01-02")
	}

	query := `
		SELECT id, task_id, scheduled_date, status, notes, is_exception, exception_date, created_at, updated_at
		FROM task_occurrences
		WHERE task_id = $1 AND scheduled_date = ANY($2::date[])
	`
	rows, err := r.pool.Query(ctx, query, taskID, dateStrs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]model.TaskOccurrence)
	for rows.Next() {
		var occ model.TaskOccurrence
		var exceptionDate *time.Time
		err := rows.Scan(
			&occ.ID, &occ.TaskID, &occ.ScheduledDate, &occ.Status, &occ.Notes,
			&occ.IsException, &exceptionDate, &occ.CreatedAt, &occ.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if exceptionDate != nil {
			occ.ExceptionDate = exceptionDate
		}
		result[occ.ScheduledDate.Format("2006-01-02")] = occ
	}
	return result, nil
}

// DeleteByTaskAndDate удаляет конкретный экземпляр (если нужно)
func (r *OccurrenceRepository) DeleteByTaskAndDate(ctx context.Context, taskID pgtype.UUID, date time.Time) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM task_occurrences WHERE task_id = $1 AND scheduled_date = $2`,
		taskID, date)
	return err
}
