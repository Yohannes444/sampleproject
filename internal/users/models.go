package users

import (
	"time"

	"github.com/yohannesmulat/freelance-platform-backend/pkg/utils"
	"gorm.io/gorm"
)

// UserRole represents the role of a user
type UserRole string

const (
	RoleClient      UserRole = "client"
	RoleFreelancer  UserRole = "freelancer"
	RoleAdmin       UserRole = "admin"
)

// User represents a user in the system
type User struct {
	utils.SoftDeleteModel
	Email          string    `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash   string    `gorm:"not null" json:"-"`
	FirstName      string    `gorm:"not null" json:"first_name"`
	LastName       string    `gorm:"not null" json:"last_name"`
	Role           UserRole  `gorm:"type:varchar(20);not null;default:'client'" json:"role"`
	Phone          string    `json:"phone,omitempty"`
	AvatarURL      string    `json:"avatar_url,omitempty"`
	Bio            string    `gorm:"type:text" json:"bio,omitempty"`
	IsEmailVerified bool     `gorm:"default:false" json:"is_email_verified"`
	LastLoginAt    *time.Time `json:"last_login_at,omitempty"`
	GetStreamUserID *string   `gorm:"uniqueIndex" json:"getstream_user_id,omitempty"`
}

// TableName specifies the table name
func (User) TableName() string {
	return "users"
}

// BeforeCreate hook
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = utils.GenerateUUID()
	}
	return nil
}

