package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"gorm.io/gorm"

	"github.com/stevenmartinez94/todo-echo-gorm/internal/task"
)

func Register(e *echo.Echo, db *gorm.DB) {
	e.Use(middleware.Recover())
	e.Use(middleware.Logger())
	e.Use(middleware.CORS())

	api := e.Group("/api/v1")
	th := task.NewHandler(db)

	api.POST("/tasks", th.CreateTask)
	api.GET("/tasks", th.ListTasks)
	api.GET("/tasks/:id", th.GetTask)
	api.PATCH("/tasks/:id", th.UpdateTask)
	api.DELETE("/tasks/:id", th.DeleteTask)

	// healthz
	e.GET("/healthz", func(c echo.Context) error { return c.String(200, "ok") })
}
