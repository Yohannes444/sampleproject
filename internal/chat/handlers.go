package chat

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yohannesmulat/freelance-platform-backend/internal/config"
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

type CreateChannelRequest struct {
	ProjectID string `json:"project_id" binding:"required"`
}

type SendMessageRequest struct {
	ChannelID string `json:"channel_id" binding:"required"`
	Message   string `json:"message" binding:"required"`
}

// CreateChannel handles chat channel creation
// @Summary Create a chat channel
// @Description Create a chat channel for a project
// @Tags chat
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateChannelRequest true "Channel data"
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /api/chat/channels [post]
func (h *Handler) CreateChannel(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req CreateChannelRequest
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

	// Get or create GetStream users
	client, _ := h.userRepo.FindByID(project.ClientID)
	freelancerID := project.ClientID
	if project.FreelancerID != nil {
		freelancerID = *project.FreelancerID
	}

	clientStreamID, err := h.service.CreateOrGetUser(
		client.ID,
		client.Email,
		client.FirstName+" "+client.LastName,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	freelancer, _ := h.userRepo.FindByID(freelancerID)
	freelancerStreamID, err := h.service.CreateOrGetUser(
		freelancer.ID,
		freelancer.Email,
		freelancer.FirstName+" "+freelancer.LastName,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	// Create channel
	channelID, err := h.service.CreateChannel(req.ProjectID, clientStreamID, freelancerStreamID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create channel"})
		return
	}

	// Update project with channel ID
	project.GetStreamChannelID = &channelID
	h.projectRepo.Update(project)

	c.JSON(http.StatusCreated, gin.H{
		"channel_id": channelID,
		"message":    "channel created successfully",
	})
}

// GetChannelToken handles getting a channel access token
// @Summary Get channel token
// @Description Get token to access a chat channel
// @Tags chat
// @Produce json
// @Security BearerAuth
// @Param channel_id path string true "Channel ID"
// @Success 200 {object} map[string]string
// @Router /api/chat/channels/{channel_id}/token [get]
func (h *Handler) GetChannelToken(c *gin.Context) {
	channelID := c.Param("channel_id")

	// Get or create GetStream user
	user, _ := c.Get("user")
	u := user.(*users.User)

	streamUserID, err := h.service.CreateOrGetUser(
		u.ID,
		u.Email,
		u.FirstName+" "+u.LastName,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get user"})
		return
	}

	token, err := h.service.GetChannelToken(streamUserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":         token,
		"user_id":       streamUserID,
		"channel_id":    channelID,
		"api_key":       config.AppConfig.GetStreamAPIKey,
	})
}

// SendMessage handles sending a message
// @Summary Send a message
// @Description Send a message to a chat channel
// @Tags chat
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body SendMessageRequest true "Message data"
// @Success 200 {object} map[string]string
// @Router /api/chat/messages [post]
func (h *Handler) SendMessage(c *gin.Context) {
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, _ := c.Get("user")
	u := user.(*users.User)

	streamUserID, err := h.service.CreateOrGetUser(
		u.ID,
		u.Email,
		u.FirstName+" "+u.LastName,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get user"})
		return
	}

	if err := h.service.SendMessage(req.ChannelID, streamUserID, req.Message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send message"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "message sent successfully"})
}

// GetMessages handles retrieving messages
// @Summary Get messages
// @Description Get messages from a chat channel
// @Tags chat
// @Produce json
// @Security BearerAuth
// @Param channel_id path string true "Channel ID"
// @Param limit query int false "Limit"
// @Success 200 {array} object
// @Router /api/chat/channels/{channel_id}/messages [get]
func (h *Handler) GetMessages(c *gin.Context) {
	channelID := c.Param("channel_id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	messages, err := h.service.GetMessages(channelID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch messages"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"messages": messages, "note": "GetStream integration pending - messages will be available when configured"})
}

