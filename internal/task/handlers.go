package task

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type Handler struct {
	DB *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler {
	return &Handler{DB: db}
}

// POST /api/v1/tasks
func (h *Handler) CreateTask(c echo.Context) error {
	var t Task
	if err := c.Bind(&t); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid body")
	}
	if t.Title == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "title is required")
	}
	if err := h.DB.Create(&t).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusCreated, t)
}

// GET /api/v1/tasks
func (h *Handler) ListTasks(c echo.Context) error {
	var tasks []Task
	if err := h.DB.Order("created_at desc").Find(&tasks).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, tasks)
}

// GET /api/v1/tasks/:id
func (h *Handler) GetTask(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var t Task
	if err := h.DB.First(&t, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "task not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, t)
}

// PATCH /api/v1/tasks/:id
func (h *Handler) UpdateTask(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var existing Task
	if err := h.DB.First(&existing, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return echo.NewHTTPError(http.StatusNotFound, "task not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	var payload struct {
		Title     *string `json:"title"`
		Completed *bool   `json:"completed"`
	}
	if err := c.Bind(&payload); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid body")
	}

	if payload.Title != nil {
		existing.Title = *payload.Title
	}
	if payload.Completed != nil {
		existing.Completed = *payload.Completed
	}

	if err := h.DB.Save(&existing).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, existing)
}

// DELETE /api/v1/tasks/:id
func (h *Handler) DeleteTask(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.DB.Delete(&Task{}, id).Error; err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.NoContent(http.StatusNoContent)
}
