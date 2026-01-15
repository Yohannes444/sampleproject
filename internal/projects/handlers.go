package projects

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yohannesmulat/freelance-platform-backend/pkg/utils"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{
		repo: repo,
	}
}

type CreateProjectRequest struct {
	Title       string       `json:"title" binding:"required"`
	Description string       `json:"description" binding:"required"`
	Type        ProjectType  `json:"type" binding:"required,oneof=remote onsite hybrid"`
	Budget      *float64     `json:"budget,omitempty"`
	Currency    string       `json:"currency,omitempty"`
	Deadline    *string      `json:"deadline,omitempty"`
	Skills      []string     `json:"skills,omitempty"`
	Category    string       `json:"category,omitempty"`
	Location    string       `json:"location,omitempty"`
}

type UpdateProjectRequest struct {
	Title       *string       `json:"title,omitempty"`
	Description *string       `json:"description,omitempty"`
	Type        *ProjectType  `json:"type,omitempty"`
	Status      *ProjectStatus `json:"status,omitempty"`
	Budget      *float64      `json:"budget,omitempty"`
	Currency    *string       `json:"currency,omitempty"`
	Deadline    *string       `json:"deadline,omitempty"`
	Skills      []string      `json:"skills,omitempty"`
	Category    *string       `json:"category,omitempty"`
	Location    *string       `json:"location,omitempty"`
}

// CreateProject handles project creation
// @Summary Create a new project
// @Description Create a new project/job post
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateProjectRequest true "Project data"
// @Success 201 {object} Project
// @Failure 400 {object} map[string]string
// @Router /api/projects [post]
func (h *Handler) CreateProject(c *gin.Context) {
	userID, _ := c.Get("user_id")
	clientID := userID.(string)

	var req CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	project := &Project{
		ClientID:    clientID,
		Title:       req.Title,
		Description: req.Description,
		Type:        req.Type,
		Status:      ProjectStatusOpen, // Set to open so freelancers can see and apply
	}

	if req.Budget != nil {
		project.Budget = *req.Budget
	}
	if req.Currency != "" {
		project.Currency = req.Currency
	}
	if req.Skills != nil {
		project.Skills = utils.StringArray(req.Skills)
	}
	if req.Category != "" {
		project.Category = req.Category
	}
	if req.Location != "" {
		project.Location = req.Location
	}

	// Parse deadline if provided
	if req.Deadline != nil && *req.Deadline != "" {
		deadline, err := time.Parse(time.RFC3339, *req.Deadline)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deadline format, use RFC3339 (e.g., 2024-12-31T00:00:00Z)"})
			return
		}
		project.Deadline = &deadline
	}

	if err := h.repo.Create(project); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create project", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, project)
}

// GetProject handles getting a single project
// @Summary Get a project
// @Description Get project by ID
// @Tags projects
// @Produce json
// @Security BearerAuth
// @Param id path string true "Project ID"
// @Success 200 {object} Project
// @Failure 404 {object} map[string]string
// @Router /api/projects/{id} [get]
func (h *Handler) GetProject(c *gin.Context) {
	id := c.Param("id")
	project, err := h.repo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	c.JSON(http.StatusOK, project)
}

// ListProjects handles listing projects
// @Summary List projects
// @Description Get list of projects with pagination
// @Tags projects
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Param type query string false "Filter by type"
// @Param status query string false "Filter by status"
// @Success 200 {array} Project
// @Router /api/projects [get]
func (h *Handler) ListProjects(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	projectType := c.Query("type")
	status := c.Query("status")

	var projects []Project
	var err error

	if projectType != "" && status == string(ProjectStatusOpen) {
		projects, err = h.repo.FindOpenProjects(limit, offset)
	} else {
		projects, err = h.repo.FindOpenProjects(limit, offset)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch projects"})
		return
	}

	c.JSON(http.StatusOK, projects)
}

// ListMyProjects handles listing user's projects
// @Summary List my projects
// @Description Get list of current user's projects
// @Tags projects
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Success 200 {array} Project
// @Router /api/projects/my [get]
func (h *Handler) ListMyProjects(c *gin.Context) {
	userID, _ := c.Get("user_id")
	clientID := userID.(string)

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	projects, err := h.repo.FindByClientID(clientID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch projects"})
		return
	}

	c.JSON(http.StatusOK, projects)
}

// UpdateProject handles project updates
// @Summary Update a project
// @Description Update project details
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Project ID"
// @Param request body UpdateProjectRequest true "Update data"
// @Success 200 {object} Project
// @Failure 404 {object} map[string]string
// @Router /api/projects/{id} [put]
func (h *Handler) UpdateProject(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")

	project, err := h.repo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	// Check ownership
	if project.ClientID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	var req UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update fields
	if req.Title != nil {
		project.Title = *req.Title
	}
	if req.Description != nil {
		project.Description = *req.Description
	}
	if req.Type != nil {
		project.Type = *req.Type
	}
	if req.Status != nil {
		project.Status = *req.Status
	}
	if req.Budget != nil {
		project.Budget = *req.Budget
	}
	if req.Currency != nil {
		project.Currency = *req.Currency
	}
	if req.Skills != nil {
		project.Skills = utils.StringArray(req.Skills)
	}
	if req.Category != nil {
		project.Category = *req.Category
	}
	if req.Location != nil {
		project.Location = *req.Location
	}

	if err := h.repo.Update(project); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update project"})
		return
	}

	c.JSON(http.StatusOK, project)
}

// DeleteProject handles project deletion (soft delete)
// @Summary Delete a project
// @Description Soft delete a project
// @Tags projects
// @Produce json
// @Security BearerAuth
// @Param id path string true "Project ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/projects/{id} [delete]
func (h *Handler) DeleteProject(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")

	project, err := h.repo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	// Check ownership
	if project.ClientID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.repo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete project"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "project deleted successfully"})
}

