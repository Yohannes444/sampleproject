package projects

import (
	"time"

	"github.com/yohannesmulat/freelance-platform-backend/pkg/utils"
)

// ProjectType represents the type of project location
type ProjectType string

const (
	ProjectTypeRemote ProjectType = "remote"
	ProjectTypeOnSite ProjectType = "onsite"
	ProjectTypeHybrid ProjectType = "hybrid"
)

// ProjectStatus represents the status of a project
type ProjectStatus string

const (
	ProjectStatusDraft      ProjectStatus = "draft"
	ProjectStatusOpen       ProjectStatus = "open"
	ProjectStatusInProgress ProjectStatus = "in_progress"
	ProjectStatusCompleted  ProjectStatus = "completed"
	ProjectStatusCancelled  ProjectStatus = "cancelled"
)

// Project represents a project/job post
type Project struct {
	utils.SoftDeleteModel
	ClientID           string            `gorm:"type:uuid;not null;index" json:"client_id"`
	Title              string            `gorm:"not null" json:"title"`
	Description        string            `gorm:"type:text;not null" json:"description"`
	Type               ProjectType       `gorm:"type:varchar(20);not null" json:"type"`
	Status             ProjectStatus     `gorm:"type:varchar(20);not null;default:'draft'" json:"status"`
	Budget             float64           `gorm:"type:decimal(10,2)" json:"budget,omitempty"`
	Currency           string            `gorm:"type:varchar(3);default:'USD'" json:"currency,omitempty"`
	Deadline           *time.Time        `json:"deadline,omitempty"`
	Skills             utils.StringArray `gorm:"type:text[]" json:"skills,omitempty"`
	Category           string            `json:"category,omitempty"`
	Location           string            `json:"location,omitempty"`
	FreelancerID       *string           `gorm:"type:uuid;index" json:"freelancer_id,omitempty"`
	StartedAt          *time.Time        `json:"started_at,omitempty"`
	CompletedAt        *time.Time        `json:"completed_at,omitempty"`
	GetStreamChannelID *string           `gorm:"uniqueIndex" json:"getstream_channel_id,omitempty"`
}

// TableName specifies the table name
func (Project) TableName() string {
	return "projects"
}
