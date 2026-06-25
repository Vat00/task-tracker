package service

import (
	"context"
	"errors"
	"fmt"
	"task-tracker/internal/model"
	"task-tracker/internal/repository"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type OccurrenceService struct {
	occRepo  *repository.OccurrenceRepository
	taskRepo *repository.TaskRepository
}

func NewOccurrenceService(occRepo *repository.OccurrenceRepository, taskRepo *repository.TaskRepository) *OccurrenceService {
	return &OccurrenceService{occRepo: occRepo, taskRepo: taskRepo}
}

func (s *OccurrenceService) UpdateStatus(ctx context.Context, taskIDStr string, dateStr string, status model.OccurrenceStatus) (model.TaskOccurrence, error) {
	// валидация
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return model.TaskOccurrence{}, fmt.Errorf("invalid date format: %w", err)
	}

	var taskID pgtype.UUID
	if err := taskID.Scan(taskIDStr); err != nil {
		return model.TaskOccurrence{}, errors.New("invalid task id")
	}

	// проверяем, что задача существует
	_, err = s.taskRepo.GetByID(ctx, taskIDStr)
	if err != nil {
		return model.TaskOccurrence{}, fmt.Errorf("task not found: %w", err)
	}

	// проверяем, что дата соответствует правилу повторения (или это исключение)
	// Для простоты разрешаем менять статус у любого повторения, даже если оно выходит за рамки правил
	// В реальной системе можно проверить
	occ := model.TaskOccurrence{
		TaskID:        taskID,
		ScheduledDate: date,
		Status:        status,
		Notes:         "",
		IsException:   false, // не исключение
	}
	return s.occRepo.Upsert(ctx, occ)
}

func (s *OccurrenceService) Cancel(ctx context.Context, taskIDStr, dateStr string) (model.TaskOccurrence, error) {
	return s.UpdateStatus(ctx, taskIDStr, dateStr, model.StatusCancelled)
}

func (s *OccurrenceService) MakeException(ctx context.Context, taskIDStr, dateStr string, newDate *string, newStatus *model.OccurrenceStatus) (model.TaskOccurrence, error) {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return model.TaskOccurrence{}, fmt.Errorf("invalid date format: %w", err)
	}
	var taskID pgtype.UUID
	if err := taskID.Scan(taskIDStr); err != nil {
		return model.TaskOccurrence{}, errors.New("invalid task id")
	}

	// базовая структура
	occ := model.TaskOccurrence{
		TaskID:        taskID,
		ScheduledDate: date,
		Status:        model.StatusPending,
		IsException:   true,
	}
	if newStatus != nil {
		occ.Status = *newStatus
	}
	if newDate != nil {
		parsed, err := time.Parse("2006-01-02", *newDate)
		if err != nil {
			return model.TaskOccurrence{}, fmt.Errorf("invalid new date: %w", err)
		}
		occ.ExceptionDate = &parsed
		// при переносе меняем scheduled_date? Или scheduled_date остается исходной, а exception_date хранит новую дату.
		// Логика: scheduled_date - изначальная дата по правилу, exception_date - куда перенесено. Но проще: меняем scheduled_date.
		// Сделаем так: scheduled_date = parsed (новая дата), original_scheduled_date = исходная. Но у нас нет поля original.
		// Для простоты: если передан newDate, то scheduled_date становится новой датой, а старая забывается.
		occ.ScheduledDate = parsed
	}

	return s.occRepo.Upsert(ctx, occ)
}
