package milestones

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yohannesmulat/freelance-platform-backend/internal/projects"
)

type Handler struct {
	repo        *Repository
	projectRepo *projects.Repository
}

func NewHandler(repo *Repository, projectRepo *projects.Repository) *Handler {
	return &Handler{
		repo:        repo,
		projectRepo: projectRepo,
	}
}

type CreateMilestoneRequest struct {
	ProjectID   string   `json:"project_id" binding:"required"`
	Title       string   `json:"title" binding:"required"`
	Description string   `json:"description,omitempty"`
	Amount      *float64 `json:"amount,omitempty"`
	Currency    string   `json:"currency,omitempty"`
	DueDate     *string  `json:"due_date,omitempty"`
	Order       int      `json:"order,omitempty"`
}

type UpdateMilestoneRequest struct {
	Title       *string          `json:"title,omitempty"`
	Description *string          `json:"description,omitempty"`
	Status      *MilestoneStatus  `json:"status,omitempty"`
	Amount      *float64          `json:"amount,omitempty"`
	Currency    *string           `json:"currency,omitempty"`
	DueDate     *string           `json:"due_date,omitempty"`
	Order       *int              `json:"order,omitempty"`
}

// CreateMilestone handles milestone creation
// @Summary Create a milestone
// @Description Create a new milestone for a project
// @Tags milestones
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateMilestoneRequest true "Milestone data"
// @Success 201 {object} Milestone
// @Failure 400 {object} map[string]string
// @Router /api/milestones [post]
func (h *Handler) CreateMilestone(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req CreateMilestoneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify project exists and user has access
	project, err := h.projectRepo.FindByID(req.ProjectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	// Check if user is client or freelancer for this project
	if project.ClientID != userID && (project.FreelancerID == nil || *project.FreelancerID != userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	milestone := &Milestone{
		ProjectID: req.ProjectID,
		Title:     req.Title,
		Status:    MilestoneStatusPending,
		Order:     req.Order,
	}

	if req.Description != "" {
		milestone.Description = req.Description
	}
	if req.Amount != nil {
		milestone.Amount = *req.Amount
	}
	if req.Currency != "" {
		milestone.Currency = req.Currency
	}
	if req.DueDate != nil {
		dueDate, err := time.Parse(time.RFC3339, *req.DueDate)
		if err == nil {
			milestone.DueDate = &dueDate
		}
	}

	if err := h.repo.Create(milestone); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create milestone"})
		return
	}

	c.JSON(http.StatusCreated, milestone)
}

// GetMilestone handles getting a single milestone
// @Summary Get a milestone
// @Description Get milestone by ID
// @Tags milestones
// @Produce json
// @Security BearerAuth
// @Param id path string true "Milestone ID"
// @Success 200 {object} Milestone
// @Failure 404 {object} map[string]string
// @Router /api/milestones/{id} [get]
func (h *Handler) GetMilestone(c *gin.Context) {
	id := c.Param("id")
	milestone, err := h.repo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "milestone not found"})
		return
	}

	c.JSON(http.StatusOK, milestone)
}

// ListMilestonesByProject handles listing milestones for a project
// @Summary List milestones for a project
// @Description Get all milestones for a specific project
// @Tags milestones
// @Produce json
// @Security BearerAuth
// @Param id path string true "Project ID"
// @Success 200 {array} Milestone
// @Router /api/projects/{id}/milestones [get]
func (h *Handler) ListMilestonesByProject(c *gin.Context) {
	projectID := c.Param("id")
	milestones, err := h.repo.FindByProjectID(projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch milestones"})
		return
	}

	c.JSON(http.StatusOK, milestones)
}

// UpdateMilestone handles milestone updates
// @Summary Update a milestone
// @Description Update milestone details
// @Tags milestones
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Milestone ID"
// @Param request body UpdateMilestoneRequest true "Update data"
// @Success 200 {object} Milestone
// @Failure 404 {object} map[string]string
// @Router /api/milestones/{id} [put]
func (h *Handler) UpdateMilestone(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")

	milestone, err := h.repo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "milestone not found"})
		return
	}

	// Verify project access
	project, err := h.projectRepo.FindByID(milestone.ProjectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	if project.ClientID != userID && (project.FreelancerID == nil || *project.FreelancerID != userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	var req UpdateMilestoneRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update fields
	if req.Title != nil {
		milestone.Title = *req.Title
	}
	if req.Description != nil {
		milestone.Description = *req.Description
	}
	if req.Status != nil {
		milestone.Status = *req.Status
		if *req.Status == MilestoneStatusCompleted {
			now := time.Now()
			milestone.CompletedAt = &now
		}
	}
	if req.Amount != nil {
		milestone.Amount = *req.Amount
	}
	if req.Currency != nil {
		milestone.Currency = *req.Currency
	}
	if req.DueDate != nil {
		dueDate, err := time.Parse(time.RFC3339, *req.DueDate)
		if err == nil {
			milestone.DueDate = &dueDate
		}
	}
	if req.Order != nil {
		milestone.Order = *req.Order
	}

	if err := h.repo.Update(milestone); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update milestone"})
		return
	}

	c.JSON(http.StatusOK, milestone)
}

// DeleteMilestone handles milestone deletion (soft delete)
// @Summary Delete a milestone
// @Description Soft delete a milestone
// @Tags milestones
// @Produce json
// @Security BearerAuth
// @Param id path string true "Milestone ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /api/milestones/{id} [delete]
func (h *Handler) DeleteMilestone(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")

	milestone, err := h.repo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "milestone not found"})
		return
	}

	// Verify project access
	project, err := h.projectRepo.FindByID(milestone.ProjectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	if project.ClientID != userID && (project.FreelancerID == nil || *project.FreelancerID != userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	if err := h.repo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete milestone"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "milestone deleted successfully"})
}

