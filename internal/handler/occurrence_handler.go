package handler

import (
	"net/http"
	"task-tracker/internal/model"
	"task-tracker/internal/service"

	"github.com/gin-gonic/gin"
)

type OccurrenceHandler struct {
	svc *service.OccurrenceService
}

func NewOccurrenceHandler(svc *service.OccurrenceService) *OccurrenceHandler {
	return &OccurrenceHandler{svc: svc}
}

type UpdateStatusRequest struct {
	Status model.OccurrenceStatus `json:"status" binding:"required"`
}

// @Summary Обновить статус экземпляра задачи
// @Tags occurrences
// @Param task_id path string true "Task ID"
// @Param date path string true "Date (YYYY-MM-DD)"
// @Param input body UpdateStatusRequest true "Новый статус"
// @Success 200 {object} model.TaskOccurrence
// @Router /tasks/{task_id}/occurrences/{date} [patch]
func (h *OccurrenceHandler) UpdateStatus(c *gin.Context) {
	taskID := c.Param("id")
	date := c.Param("date")
	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	occ, err := h.svc.UpdateStatus(c.Request.Context(), taskID, date, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, occ)
}

// @Summary Отменить экземпляр задачи
// @Tags occurrences
// @Param task_id path string true "Task ID"
// @Param date path string true "Date (YYYY-MM-DD)"
// @Success 200 {object} model.TaskOccurrence
// @Router /tasks/{task_id}/occurrences/{date} [delete]
func (h *OccurrenceHandler) Cancel(c *gin.Context) {
	taskID := c.Param("id")
	date := c.Param("date")
	occ, err := h.svc.Cancel(c.Request.Context(), taskID, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, occ)
}

type MakeExceptionRequest struct {
	NewDate *string                 `json:"new_date"`
	Status  *model.OccurrenceStatus `json:"status"`
}

// @Summary Создать исключение для экземпляра
// @Tags occurrences
// @Param task_id path string true "Task ID"
// @Param date path string true "Date (YYYY-MM-DD)"
// @Param input body MakeExceptionRequest true "Параметры исключения"
// @Success 200 {object} model.TaskOccurrence
// @Router /tasks/{task_id}/occurrences/{date}/exception [post]
func (h *OccurrenceHandler) MakeException(c *gin.Context) {
	taskID := c.Param("id")
	date := c.Param("date")
	var req MakeExceptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	occ, err := h.svc.MakeException(c.Request.Context(), taskID, date, req.NewDate, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, occ)
}
