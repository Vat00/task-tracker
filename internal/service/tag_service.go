package service

import (
	"context"
	"errors"
	"task-tracker/internal/model"
	"task-tracker/internal/repository"

	"github.com/jackc/pgx/v5/pgtype"
)

type TagService struct {
	tagRepo  *repository.TagRepository
	taskRepo *repository.TaskRepository
}

func NewTagService(tagRepo *repository.TagRepository, taskRepo *repository.TaskRepository) *TagService {
	return &TagService{tagRepo: tagRepo, taskRepo: taskRepo}
}

func (s *TagService) GetAll(ctx context.Context) ([]model.Tag, error) {
	return s.tagRepo.GetAll(ctx)
}

func (s *TagService) AddTagToTask(ctx context.Context, taskIDStr string, tagIDStr string) error {
	var taskID, tagID pgtype.UUID
	if err := taskID.Scan(taskIDStr); err != nil {
		return errors.New("invalid task id")
	}
	if err := tagID.Scan(tagIDStr); err != nil {
		return errors.New("invalid tag id")
	}

	// проверим существование задачи
	_, err := s.taskRepo.GetByID(ctx, taskIDStr)
	if err != nil {
		return err
	}
	if _, err := s.tagRepo.GetByID(ctx, tagID); err != nil {
		return err
	}
	return s.tagRepo.AddTagToTask(ctx, taskID, tagID)
}

func (s *TagService) RemoveTagFromTask(ctx context.Context, taskIDStr string, tagIDStr string) error {
	var taskID, tagID pgtype.UUID
	if err := taskID.Scan(taskIDStr); err != nil {
		return errors.New("invalid task id")
	}
	if err := tagID.Scan(tagIDStr); err != nil {
		return errors.New("invalid tag id")
	}

	// запрет удаления тагов
	tag, err := s.tagRepo.GetByID(ctx, tagID)
	if err != nil {
		return err
	}
	if tag.System {
		return errors.New("cannot remove system tag from task")
	}
	return s.tagRepo.RemoveTagFromTask(ctx, taskID, tagID)
}
