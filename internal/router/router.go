package router

import (
	"task-tracker/internal/handler"
	"task-tracker/internal/repository"
	"task-tracker/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(pool *pgxpool.Pool) *gin.Engine {
	r := gin.Default()

	// Repos
	taskRepo := repository.NewTaskRepository(pool)
	occRepo := repository.NewOccurrenceRepository(pool)
	tagRepo := repository.NewTagRepository(pool)

	// Services
	taskSvc := service.NewTaskService(taskRepo, occRepo)
	occSvc := service.NewOccurrenceService(occRepo, taskRepo)
	tagSvc := service.NewTagService(tagRepo, taskRepo)

	// Handlers
	taskH := handler.NewTaskHandler(taskSvc)
	occH := handler.NewOccurrenceHandler(occSvc)
	tagH := handler.NewTagHandler(tagSvc)

	v1 := r.Group("/api/v1")
	{
		tasks := v1.Group("/tasks")
		{
			tasks.POST("", taskH.Create)
			tasks.GET("", taskH.ListOccurrences) // ?start_date&end_date&status
			tasks.GET("/:id", taskH.GetByID)
			tasks.PUT("/:id", taskH.Update)
			tasks.DELETE("/:id", taskH.Delete)

			// occurrences
			tasks.PATCH("/:id/occurrences/:date", occH.UpdateStatus)
			tasks.DELETE("/:id/occurrences/:date", occH.Cancel)

			// exceptions (bonus)
			tasks.POST("/:id/occurrences/:date/exception", occH.MakeException)

			// tags
			tasks.POST("/:id/tags", tagH.AddTag)
			tasks.DELETE("/:id/tags/:tagId", tagH.RemoveTag)
		}

		tags := v1.Group("/tags")
		{
			tags.GET("", tagH.List)
			// создание/удаление тегов (не системных) можно добавить по желанию
		}
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	return r
}
