package handler

import (
	"errors"
	"net/http"
	"task-tracker/internal/model"
	"task-tracker/internal/repository"
	"task-tracker/internal/service"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

type TaskHandler struct {
	svc *service.TaskService
}

func NewTaskHandler(svc *service.TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

type CreateTaskRequest struct {
	Title                   string               `json:"title" binding:"required"`
	Description             string               `json:"description"`
	RecurrenceType          model.RecurrenceType `json:"recurrence_type" binding:"required"`
	RecurrenceInterval      int                  `json:"recurrence_interval"`
	RecurrenceMonthDay      int                  `json:"recurrence_month_day"`
	RecurrenceSpecificDates []string             `json:"recurrence_specific_dates"`
	RecurrenceEvenOdd       string               `json:"recurrence_even_odd"`
	RecurrenceStartDate     *string              `json:"recurrence_start_date"`
	RecurrenceEndDate       *string              `json:"recurrence_end_date"`
	ScheduledDate           *string              `json:"scheduled_date"`
}

type UpdateTaskRequest struct {
	Title                   string               `json:"title" binding:"required"`
	Description             string               `json:"description"`
	RecurrenceType          model.RecurrenceType `json:"recurrence_type" binding:"required"`
	RecurrenceInterval      int                  `json:"recurrence_interval"`
	RecurrenceMonthDay      int                  `json:"recurrence_month_day"`
	RecurrenceSpecificDates []string             `json:"recurrence_specific_dates"`
	RecurrenceEvenOdd       string               `json:"recurrence_even_odd"`
	RecurrenceStartDate     *string              `json:"recurrence_start_date"`
	RecurrenceEndDate       *string              `json:"recurrence_end_date"`
}

// @Summary Создать задачу
// @Tags tasks
// @Accept json
// @Produce json
// @Param X-User-Id header string true "User ID (UUID)"
// @Param input body CreateTaskRequest true "Данные задачи"
// @Success 201 {object} model.Task
// @Failure 400 {object} map[string]string
// @Router /tasks [post]
func (h *TaskHandler) Create(c *gin.Context) {
	userID, ok := parseUserID(c)
	if !ok {
		return
	}

	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	startDate, endDate, scheduledDate, ok := parseTaskDates(c, req.RecurrenceStartDate, req.RecurrenceEndDate, req.ScheduledDate, req.RecurrenceType)
	if !ok {
		return
	}

	if req.RecurrenceInterval == 0 {
		req.RecurrenceInterval = 1
	}
	if req.RecurrenceMonthDay == 0 {
		req.RecurrenceMonthDay = 1
	}

	task := model.Task{
		UserID:                  userID,
		Title:                   req.Title,
		Description:             req.Description,
		RecurrenceType:          req.RecurrenceType,
		RecurrenceInterval:      req.RecurrenceInterval,
		RecurrenceMonthDay:      req.RecurrenceMonthDay,
		RecurrenceSpecificDates: req.RecurrenceSpecificDates,
		RecurrenceEvenOdd:       req.RecurrenceEvenOdd,
		RecurrenceStartDate:     startDate,
		RecurrenceEndDate:       endDate,
	}

	created, err := h.svc.Create(c.Request.Context(), task, scheduledDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, created)
}

// @Summary Получить список задач-экземпляров за период
// @Tags tasks
// @Param start_date query string true "YYYY-MM-DD"
// @Param end_date query string true "YYYY-MM-DD"
// @Param status query string false "статус (pending, completed, cancelled)"
// @Param X-User-Id header string true "User ID"
// @Success 200 {array} service.OccurrenceDTO
// @Router /tasks [get]
func (h *TaskHandler) ListOccurrences(c *gin.Context) {
	userIDStr := c.GetHeader("X-User-Id")
	if userIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "X-User-Id header required"})
		return
	}
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")
	statusFilter := c.Query("status")

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date"})
		return
	}
	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_date"})
		return
	}

	occurrences, err := h.svc.GetOccurrencesForUser(c.Request.Context(), userIDStr, startDate, endDate, statusFilter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, occurrences)
}

// @Summary Получить задачу по ID
// @Tags tasks
// @Param id path string true "Task ID"
// @Success 200 {object} model.Task
// @Failure 404 {object} map[string]string
// @Router /tasks/{id} [get]
func (h *TaskHandler) GetByID(c *gin.Context) {
	task, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, task)
}

// @Summary Обновить задачу
// @Tags tasks
// @Accept json
// @Produce json
// @Param id path string true "Task ID"
// @Param input body UpdateTaskRequest true "Данные задачи"
// @Success 200 {object} model.Task
// @Failure 404 {object} map[string]string
// @Router /tasks/{id} [put]
func (h *TaskHandler) Update(c *gin.Context) {
	id := c.Param("id")

	existing, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var req UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	startDate, endDate, _, ok := parseTaskDates(c, req.RecurrenceStartDate, req.RecurrenceEndDate, nil, req.RecurrenceType)
	if !ok {
		return
	}

	if req.RecurrenceInterval == 0 {
		req.RecurrenceInterval = 1
	}
	if req.RecurrenceMonthDay == 0 {
		req.RecurrenceMonthDay = 1
	}

	existing.Title = req.Title
	existing.Description = req.Description
	existing.RecurrenceType = req.RecurrenceType
	existing.RecurrenceInterval = req.RecurrenceInterval
	existing.RecurrenceMonthDay = req.RecurrenceMonthDay
	existing.RecurrenceSpecificDates = req.RecurrenceSpecificDates
	existing.RecurrenceEvenOdd = req.RecurrenceEvenOdd
	existing.RecurrenceStartDate = startDate
	existing.RecurrenceEndDate = endDate

	if err := h.svc.Update(c.Request.Context(), existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, updated)
}

// @Summary Удалить задачу
// @Tags tasks
// @Param id path string true "Task ID"
// @Success 204
// @Failure 404 {object} map[string]string
// @Router /tasks/{id} [delete]
func (h *TaskHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if _, err := h.svc.GetByID(c.Request.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func parseUserID(c *gin.Context) (pgtype.UUID, bool) {
	userIDStr := c.GetHeader("X-User-Id")
	if userIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "X-User-Id header required"})
		return pgtype.UUID{}, false
	}
	var userID pgtype.UUID
	if err := userID.Scan(userIDStr); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return pgtype.UUID{}, false
	}
	return userID, true
}

func parseTaskDates(
	c *gin.Context,
	startStr, endStr, scheduledStr *string,
	recurrenceType model.RecurrenceType,
) (*time.Time, *time.Time, *time.Time, bool) {
	var startDate, endDate, scheduledDate *time.Time

	if startStr != nil {
		t, err := time.Parse("2006-01-02", *startStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid recurrence_start_date format"})
			return nil, nil, nil, false
		}
		startDate = &t
	}
	if endStr != nil {
		t, err := time.Parse("2006-01-02", *endStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid recurrence_end_date format"})
			return nil, nil, nil, false
		}
		endDate = &t
	}
	if scheduledStr != nil {
		t, err := time.Parse("2006-01-02", *scheduledStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid scheduled_date format"})
			return nil, nil, nil, false
		}
		scheduledDate = &t
	}

	if recurrenceType == model.RecurrenceNone && scheduledDate == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "scheduled_date is required when recurrence_type is none"})
		return nil, nil, nil, false
	}

	return startDate, endDate, scheduledDate, true
}
