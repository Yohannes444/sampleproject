package proposals

import (
	"time"

	"github.com/yohannesmulat/freelance-platform-backend/pkg/utils"
)

// ProposalStatus represents the status of a proposal
type ProposalStatus string

const (
	ProposalStatusSent     ProposalStatus = "sent"
	ProposalStatusAccepted ProposalStatus = "accepted"
	ProposalStatusRejected ProposalStatus = "rejected"
	ProposalStatusWithdrawn ProposalStatus = "withdrawn"
)

// Proposal represents a proposal sent by a freelancer or client
type Proposal struct {
	utils.SoftDeleteModel
	ProjectID     string         `gorm:"type:uuid;not null;index" json:"project_id"`
	SenderID      string         `gorm:"type:uuid;not null;index" json:"sender_id"`
	ReceiverID   string         `gorm:"type:uuid;not null;index" json:"receiver_id"`
	Message       string         `gorm:"type:text;not null" json:"message"`
	ProposedPrice float64        `gorm:"type:decimal(10,2)" json:"proposed_price,omitempty"`
	Currency      string         `gorm:"type:varchar(3);default:'USD'" json:"currency,omitempty"`
	Status        ProposalStatus `gorm:"type:varchar(20);not null;default:'sent'" json:"status"`
	EstimatedDays int            `json:"estimated_days,omitempty"`
	RespondedAt   *time.Time     `json:"responded_at,omitempty"`
}

// TableName specifies the table name
func (Proposal) TableName() string {
	return "proposals"
}

