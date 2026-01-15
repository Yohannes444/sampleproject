package proposals

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yohannesmulat/freelance-platform-backend/internal/projects"
	"github.com/yohannesmulat/freelance-platform-backend/internal/users"
)

type Handler struct {
	repo        *Repository
	projectRepo *projects.Repository
	userRepo    *users.Repository
}

func NewHandler(repo *Repository, projectRepo *projects.Repository, userRepo *users.Repository) *Handler {
	return &Handler{
		repo:        repo,
		projectRepo: projectRepo,
		userRepo:    userRepo,
	}
}

type CreateProposalRequest struct {
	ProjectID     string   `json:"project_id" binding:"required"`
	ReceiverID    string   `json:"receiver_id" binding:"required"`
	Message       string   `json:"message" binding:"required"`
	ProposedPrice *float64 `json:"proposed_price,omitempty"`
	Currency      string   `json:"currency,omitempty"`
	EstimatedDays *int     `json:"estimated_days,omitempty"`
}

type UpdateProposalStatusRequest struct {
	Status ProposalStatus `json:"status" binding:"required,oneof=accepted rejected withdrawn"`
}

// CreateProposal handles proposal creation
// @Summary Create a proposal
// @Description Send a proposal for a project
// @Tags proposals
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateProposalRequest true "Proposal data"
// @Success 201 {object} Proposal
// @Failure 400 {object} map[string]string
// @Router /api/proposals [post]
func (h *Handler) CreateProposal(c *gin.Context) {
	userID, _ := c.Get("user_id")
	senderID := userID.(string)

	var req CreateProposalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify project exists
	_, err := h.projectRepo.FindByID(req.ProjectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}

	// Verify receiver exists
	_, err = h.userRepo.FindByID(req.ReceiverID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "receiver not found"})
		return
	}

	proposal := &Proposal{
		ProjectID:  req.ProjectID,
		SenderID:   senderID,
		ReceiverID: req.ReceiverID,
		Message:    req.Message,
		Status:     ProposalStatusSent,
	}

	if req.ProposedPrice != nil {
		proposal.ProposedPrice = *req.ProposedPrice
	}
	if req.Currency != "" {
		proposal.Currency = req.Currency
	}
	if req.EstimatedDays != nil {
		proposal.EstimatedDays = *req.EstimatedDays
	}

	if err := h.repo.Create(proposal); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create proposal"})
		return
	}

	c.JSON(http.StatusCreated, proposal)
}

// GetProposal handles getting a single proposal
// @Summary Get a proposal
// @Description Get proposal by ID
// @Tags proposals
// @Produce json
// @Security BearerAuth
// @Param id path string true "Proposal ID"
// @Success 200 {object} Proposal
// @Failure 404 {object} map[string]string
// @Router /api/proposals/{id} [get]
func (h *Handler) GetProposal(c *gin.Context) {
	id := c.Param("id")
	proposal, err := h.repo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "proposal not found"})
		return
	}

	c.JSON(http.StatusOK, proposal)
}

// ListProposalsByProject handles listing proposals for a project
// @Summary List proposals for a project
// @Description Get all proposals for a specific project
// @Tags proposals
// @Produce json
// @Security BearerAuth
// @Param id path string true "Project ID"
// @Success 200 {array} Proposal
// @Router /api/projects/{id}/proposals [get]
func (h *Handler) ListProposalsByProject(c *gin.Context) {
	projectID := c.Param("id")
	proposals, err := h.repo.FindByProjectID(projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch proposals"})
		return
	}

	c.JSON(http.StatusOK, proposals)
}

// ListMyProposals handles listing user's proposals
// @Summary List my proposals
// @Description Get proposals sent or received by current user
// @Tags proposals
// @Produce json
// @Security BearerAuth
// @Param type query string false "Filter: sent or received"
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Success 200 {array} Proposal
// @Router /api/proposals/my [get]
func (h *Handler) ListMyProposals(c *gin.Context) {
	userID, _ := c.Get("user_id")
	proposalType := c.Query("type")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	var proposals []Proposal
	var err error

	if proposalType == "sent" {
		proposals, err = h.repo.FindBySenderID(userID.(string), limit, offset)
	} else if proposalType == "received" {
		proposals, err = h.repo.FindByReceiverID(userID.(string), limit, offset)
	} else {
		// Get both sent and received
		sent, _ := h.repo.FindBySenderID(userID.(string), limit, offset)
		received, _ := h.repo.FindByReceiverID(userID.(string), limit, offset)
		proposals = append(sent, received...)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch proposals"})
		return
	}

	c.JSON(http.StatusOK, proposals)
}

// UpdateProposalStatus handles proposal status updates
// @Summary Update proposal status
// @Description Accept, reject, or withdraw a proposal
// @Tags proposals
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Proposal ID"
// @Param request body UpdateProposalStatusRequest true "Status update"
// @Success 200 {object} Proposal
// @Failure 404 {object} map[string]string
// @Router /api/proposals/{id}/status [put]
func (h *Handler) UpdateProposalStatus(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")

	proposal, err := h.repo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "proposal not found"})
		return
	}

	// Check authorization - only receiver can accept/reject, sender can withdraw
	if proposal.Status == ProposalStatusAccepted || proposal.Status == ProposalStatusRejected {
		c.JSON(http.StatusBadRequest, gin.H{"error": "proposal already responded to"})
		return
	}

	var req UpdateProposalStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Status == ProposalStatusWithdrawn && proposal.SenderID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "only sender can withdraw proposal"})
		return
	}

	if (req.Status == ProposalStatusAccepted || req.Status == ProposalStatusRejected) && proposal.ReceiverID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "only receiver can accept/reject proposal"})
		return
	}

	now := time.Now()
	proposal.Status = req.Status
	proposal.RespondedAt = &now

	if err := h.repo.Update(proposal); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update proposal"})
		return
	}

	// If accepted, update project with freelancer
	if req.Status == ProposalStatusAccepted {
		project, _ := h.projectRepo.FindByID(proposal.ProjectID)
		if project != nil {
			project.FreelancerID = &proposal.SenderID
			project.Status = projects.ProjectStatusInProgress
			now := time.Now()
			project.StartedAt = &now
			h.projectRepo.Update(project)
		}
	}

	c.JSON(http.StatusOK, proposal)
}

