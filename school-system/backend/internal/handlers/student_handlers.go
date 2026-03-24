package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"school-system/backend/internal/models"
	"school-system/backend/internal/repository"
)

// StudentHandlers maps API endpoints to repository operations.
type StudentHandlers struct {
	repo *repository.StudentRepository
}

// NewStudentHandlers creates handler dependencies.
func NewStudentHandlers(repo *repository.StudentRepository) *StudentHandlers {
	return &StudentHandlers{repo: repo}
}

// RegisterRoutes registers all student and dashboard routes.
func (h *StudentHandlers) RegisterRoutes(router *gin.Engine) {
	router.GET("/health", h.Health)
	router.GET("/api/students", h.ListStudents)
	router.POST("/api/students", h.CreateStudent)
	router.PUT("/api/students/:id", h.UpdateStudent)
	router.DELETE("/api/students/:id", h.DeleteStudent)
	router.GET("/api/dashboard/class-summary", h.GetClassSummary)
}

// Health returns service status.
func (h *StudentHandlers) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// ListStudents returns all students with marks.
func (h *StudentHandlers) ListStudents(c *gin.Context) {
	c.JSON(http.StatusOK, h.repo.List())
}

// CreateStudent inserts a new student record.
func (h *StudentHandlers) CreateStudent(c *gin.Context) {
	var payload models.Student
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	created, err := h.repo.Create(payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, created)
}

// UpdateStudent modifies one student by ID.
func (h *StudentHandlers) UpdateStudent(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid student id"})
		return
	}

	var payload models.Student
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	updated, err := h.repo.Update(id, payload)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updated)
}

// DeleteStudent removes one student by ID.
func (h *StudentHandlers) DeleteStudent(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid student id"})
		return
	}

	if err := h.repo.Delete(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// GetClassSummary returns class-wise dashboard statistics.
func (h *StudentHandlers) GetClassSummary(c *gin.Context) {
	c.JSON(http.StatusOK, h.repo.ClassWiseSummary())
}
