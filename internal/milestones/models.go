package milestones

import (
	"time"

	"github.com/yohannesmulat/freelance-platform-backend/pkg/utils"
)

// MilestoneStatus represents the status of a milestone
type MilestoneStatus string

const (
	MilestoneStatusPending   MilestoneStatus = "pending"
	MilestoneStatusInProgress MilestoneStatus = "in_progress"
	MilestoneStatusCompleted MilestoneStatus = "completed"
	MilestoneStatusRejected  MilestoneStatus = "rejected"
)

// Milestone represents a project milestone
type Milestone struct {
	utils.SoftDeleteModel
	ProjectID     string          `gorm:"type:uuid;not null;index" json:"project_id"`
	Title         string          `gorm:"not null" json:"title"`
	Description   string          `gorm:"type:text" json:"description,omitempty"`
	Status        MilestoneStatus `gorm:"type:varchar(20);not null;default:'pending'" json:"status"`
	Amount        float64         `gorm:"type:decimal(10,2)" json:"amount,omitempty"`
	Currency      string          `gorm:"type:varchar(3);default:'USD'" json:"currency,omitempty"`
	DueDate       *time.Time      `json:"due_date,omitempty"`
	CompletedAt   *time.Time      `json:"completed_at,omitempty"`
	Order         int             `gorm:"default:0" json:"order"`
}

// TableName specifies the table name
func (Milestone) TableName() string {
	return "milestones"
}

