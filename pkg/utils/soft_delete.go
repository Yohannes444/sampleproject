package utils

import (
	"time"

	"gorm.io/gorm"
)

// SoftDeleteModel is a base model that includes soft delete functionality
type SoftDeleteModel struct {
	ID        string         `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// BeforeCreate hook to set ID if not present
func (m *SoftDeleteModel) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = GenerateUUID()
	}
	return nil
}

// IsDeleted checks if the model is soft deleted
func (m *SoftDeleteModel) IsDeleted() bool {
	return m.DeletedAt.Valid
}

