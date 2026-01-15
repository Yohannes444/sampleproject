package chat

import (
	"time"

	"github.com/yohannesmulat/freelance-platform-backend/pkg/utils"
)

// ChatMessage represents a chat message (for local storage/backup)
type ChatMessage struct {
	utils.SoftDeleteModel
	ProjectID     string    `gorm:"type:uuid;not null;index" json:"project_id"`
	SenderID      string    `gorm:"type:uuid;not null;index" json:"sender_id"`
	GetStreamMessageID string `gorm:"uniqueIndex" json:"getstream_message_id,omitempty"`
	Content       string    `gorm:"type:text" json:"content,omitempty"`
	MessageType   string    `gorm:"type:varchar(20);default:'text'" json:"message_type"`
	SentAt        time.Time `json:"sent_at"`
}

// TableName specifies the table name
func (ChatMessage) TableName() string {
	return "chat_messages"
}

// ChatChannel represents a chat channel for a project
type ChatChannel struct {
	utils.SoftDeleteModel
	ProjectID         string `gorm:"type:uuid;not null;uniqueIndex" json:"project_id"`
	GetStreamChannelID string `gorm:"uniqueIndex;not null" json:"getstream_channel_id"`
	ClientID          string `gorm:"type:uuid;not null" json:"client_id"`
	FreelancerID      string `gorm:"type:uuid;not null" json:"freelancer_id"`
}

// TableName specifies the table name
func (ChatChannel) TableName() string {
	return "chat_channels"
}

