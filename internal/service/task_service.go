package service

import (
	"context"
	"fmt"
	"task-tracker/internal/model"
	"task-tracker/internal/repository"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type TaskService struct {
	taskRepo *repository.TaskRepository
	occRepo  *repository.OccurrenceRepository
}

func NewTaskService(taskRepo *repository.TaskRepository, occRepo *repository.OccurrenceRepository) *TaskService {
	return &TaskService{taskRepo: taskRepo, occRepo: occRepo}
}

type OccurrenceDTO struct {
	ID            string    `json:"id"` // может быть пустым для виртуальных
	TaskID        string    `json:"task_id"`
	ScheduledDate time.Time `json:"scheduled_date"`
	Status        string    `json:"status"`
	IsVirtual     bool      `json:"is_virtual"`
}

func (s *TaskService) Create(ctx context.Context, task model.Task, scheduledDate *time.Time) (model.Task, error) {
	created, err := s.taskRepo.Create(ctx, task)
	if err != nil {
		return model.Task{}, err
	}

	if task.RecurrenceType == model.RecurrenceNone {
		if scheduledDate == nil {
			return model.Task{}, fmt.Errorf("scheduled_date is required for non-recurring tasks")
		}
		_, err = s.occRepo.Upsert(ctx, model.TaskOccurrence{
			TaskID:        created.ID,
			ScheduledDate: *scheduledDate,
			Status:        model.StatusPending,
		})
		if err != nil {
			return model.Task{}, err
		}
	}

	return created, nil
}

func (s *TaskService) GetByID(ctx context.Context, id string) (model.Task, error) {
	return s.taskRepo.GetByID(ctx, id)
}

func (s *TaskService) Update(ctx context.Context, task model.Task) error {
	return s.taskRepo.Update(ctx, task)
}

func (s *TaskService) Delete(ctx context.Context, id string) error {
	return s.taskRepo.Delete(ctx, id)
}

// GetOccurrencesForUser возвращает экземпляры задач пользователя за период
func (s *TaskService) GetOccurrencesForUser(ctx context.Context, userIDStr string, start, end time.Time, statusFilter string) ([]OccurrenceDTO, error) {
	var userID pgtype.UUID
	if err := userID.Scan(userIDStr); err != nil {
		return nil, fmt.Errorf("invalid user id: %w", err)
	}

	tasks, err := s.taskRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	var result []OccurrenceDTO
	for _, task := range tasks {
		dates := GenerateDatesForPeriod(task, start, end)
		if len(dates) == 0 && task.RecurrenceType != model.RecurrenceNone {
			continue
		}
		// для простых задач без повторений: берем только occurrences из базы (если есть)
		if task.RecurrenceType == model.RecurrenceNone {
			occs, err := s.occRepo.GetByTaskAndDateRange(ctx, task.ID, start, end)
			if err != nil {
				return nil, err
			}
			for _, occ := range occs {
				if statusFilter == "" || string(occ.Status) == statusFilter {
					result = append(result, toDTO(occ, false))
				}
			}
			continue
		}

		// для повторяющихся задач
		existingMap, err := s.occRepo.GetMapByTaskAndDates(ctx, task.ID, dates)
		if err != nil {
			return nil, err
		}
		for _, d := range dates {
			if occ, ok := existingMap[d.Format("2006-01-02")]; ok {
				if statusFilter == "" || string(occ.Status) == statusFilter {
					result = append(result, toDTO(occ, false))
				}
			} else {
				// виртуальный экземпляр
				if statusFilter == "" || statusFilter == string(model.StatusPending) { // виртуальные всегда pending
					result = append(result, OccurrenceDTO{
						ID:            "",
						TaskID:        model.UUIDString(task.ID),
						ScheduledDate: d,
						Status:        string(model.StatusPending),
						IsVirtual:     true,
					})
				}
			}
		}
	}
	return result, nil
}

func toDTO(occ model.TaskOccurrence, isVirtual bool) OccurrenceDTO {
	idStr := model.UUIDString(occ.ID)
	taskIDStr := model.UUIDString(occ.TaskID)
	return OccurrenceDTO{
		ID:            idStr,
		TaskID:        taskIDStr,
		ScheduledDate: occ.ScheduledDate,
		Status:        string(occ.Status),
		IsVirtual:     isVirtual,
	}
}
