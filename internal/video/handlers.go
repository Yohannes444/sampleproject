package video

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yohannesmulat/freelance-platform-backend/internal/projects"
	"github.com/yohannesmulat/freelance-platform-backend/internal/users"
)

type Handler struct {
	service     *Service
	projectRepo *projects.Repository
	userRepo    *users.Repository
}

func NewHandler(service *Service, projectRepo *projects.Repository, userRepo *users.Repository) *Handler {
	return &Handler{
		service:     service,
		projectRepo: projectRepo,
		userRepo:    userRepo,
	}
}

type CreateCallRequest struct {
	ProjectID string `json:"project_id" binding:"required"`
	Type      string `json:"type" binding:"required,oneof=video audio"`
}

// CreateCall handles call creation
// @Summary Create a video/audio call
// @Description Create a video or audio call for a project
// @Tags video
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateCallRequest true "Call data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Router /api/calls [post]
func (h *Handler) CreateCall(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req CreateCallRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify project exists
	project, err := h.projectRepo.FindByID(req.ProjectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	// Check if user is part of the project
	if project.ClientID != userID && (project.FreelancerID == nil || *project.FreelancerID != userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "unauthorized"})
		return
	}

	// Get members
	members := []string{project.ClientID}
	if project.FreelancerID != nil {
		members = append(members, *project.FreelancerID)
	}

	// Create call
	callData, err := h.service.CreateCall(req.Type, req.ProjectID, userID.(string), members)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create call"})
		return
	}

	c.JSON(http.StatusCreated, callData)
}

// GetCall handles getting call details
// @Summary Get call details
// @Description Get details of a call
// @Tags video
// @Produce json
// @Security BearerAuth
// @Param call_id path string true "Call ID"
// @Success 200 {object} map[string]interface{}
// @Failure 404 {object} map[string]string
// @Router /api/calls/{call_id} [get]
func (h *Handler) GetCall(c *gin.Context) {
	callID := c.Param("call_id")

	callData, err := h.service.GetCall(callID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "call not found"})
		return
	}

	c.JSON(http.StatusOK, callData)
}

// GetCallToken handles getting call token
// @Summary Get call token
// @Description Get token to join a call
// @Tags video
// @Produce json
// @Security BearerAuth
// @Param call_id path string true "Call ID"
// @Success 200 {object} map[string]string
// @Router /api/calls/{call_id}/token [get]
func (h *Handler) GetCallToken(c *gin.Context) {
	callID := c.Param("call_id")
	userID, _ := c.Get("user_id")

	token, err := h.service.GetCallToken(userID.(string), callID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":  token,
		"call_id": callID,
	})
}

// EndCall handles ending a call
// @Summary End a call
// @Description End an active call
// @Tags video
// @Produce json
// @Security BearerAuth
// @Param call_id path string true "Call ID"
// @Success 200 {object} map[string]string
// @Router /api/calls/{call_id}/end [post]
func (h *Handler) EndCall(c *gin.Context) {
	callID := c.Param("call_id")

	if err := h.service.EndCall(callID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to end call"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "call ended successfully"})
}

