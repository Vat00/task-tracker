package handler

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"task-tracker/internal/service"
)

type TagHandler struct {
	svc *service.TagService
}

func NewTagHandler(svc *service.TagService) *TagHandler {
	return &TagHandler{svc: svc}
}

type AddTagRequest struct {
	TagID string `json:"tag_id" binding:"required"`
}

// @Summary Добавить тег к задаче
// @Tags tags
// @Param id path string true "Task ID"
// @Param input body AddTagRequest true "ID тега"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /tasks/{id}/tags [post]
func (h *TagHandler) AddTag(c *gin.Context) {
	taskID := c.Param("id")
	var req AddTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.AddTagToTask(c.Request.Context(), taskID, req.TagID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "tag added"})
}

// @Summary Удалить тег у задачи
// @Tags tags
// @Param id path string true "Task ID"
// @Param tagId path string true "Tag ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /tasks/{id}/tags/{tagId} [delete]
func (h *TagHandler) RemoveTag(c *gin.Context) {
	taskID := c.Param("id")
	tagID := c.Param("tagId")
	if err := h.svc.RemoveTagFromTask(c.Request.Context(), taskID, tagID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "tag removed"})
}

// @Summary Получить список всех тегов
// @Tags tags
// @Success 200 {array} model.Tag
// @Router /tags [get]
func (h *TagHandler) List(c *gin.Context) {
	tags, err := h.svc.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tags)
}
