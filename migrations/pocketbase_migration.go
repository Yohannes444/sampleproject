package main

import (
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/yohannesmulat/freelance-platform-backend/internal/config"
	"github.com/yohannesmulat/freelance-platform-backend/internal/users"
	"github.com/yohannesmulat/freelance-platform-backend/internal/projects"
	"github.com/yohannesmulat/freelance-platform-backend/internal/proposals"
	"github.com/yohannesmulat/freelance-platform-backend/internal/milestones"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// PocketBaseRecord represents a generic PocketBase record
type PocketBaseRecord struct {
	ID        string                 `json:"id"`
	Created   string                 `json:"created"`
	Updated   string                 `json:"updated"`
	Data      map[string]interface{} `json:"-"`
}

// PocketBaseCollection represents a PocketBase collection export
type PocketBaseCollection struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Type     string            `json:"type"`
	Schema   []interface{}     `json:"schema"`
	Records  []json.RawMessage `json:"records"`
}

// PocketBaseExport represents the full PocketBase JSON export
type PocketBaseExport struct {
	Collections []PocketBaseCollection `json:"collections"`
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run pocketbase_migration.go <pocketbase_export.json>")
	}

	jsonFile := os.Args[1]
	
	// Load configuration
	config.LoadConfig()
	
	// Initialize database
	db, err := gorm.Open(postgres.Open(config.AppConfig.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Read JSON file
	data, err := os.ReadFile(jsonFile)
	if err != nil {
		log.Fatalf("Failed to read JSON file: %v", err)
	}

	// Parse JSON
	var export PocketBaseExport
	if err := json.Unmarshal(data, &export); err != nil {
		log.Fatalf("Failed to parse JSON: %v", err)
	}

	log.Printf("Found %d collections to migrate", len(export.Collections))

	// Migrate each collection
	for _, collection := range export.Collections {
		log.Printf("Migrating collection: %s (%d records)", collection.Name, len(collection.Records))
		
		switch collection.Name {
		case "users":
			migrateUsers(db, collection.Records)
		case "projects":
			migrateProjects(db, collection.Records)
		case "proposals":
			migrateProposals(db, collection.Records)
		case "milestones":
			migrateMilestones(db, collection.Records)
		default:
			log.Printf("Skipping unknown collection: %s", collection.Name)
		}
	}

	log.Println("Migration completed successfully!")
}

func migrateUsers(db *gorm.DB, records []json.RawMessage) {
	for _, recordData := range records {
		var pbRecord map[string]interface{}
		if err := json.Unmarshal(recordData, &pbRecord); err != nil {
			log.Printf("Error parsing user record: %v", err)
			continue
		}

		user := users.User{
			Email:     getString(pbRecord, "email"),
			FirstName: getString(pbRecord, "firstName"),
			LastName:  getString(pbRecord, "lastName"),
		}
		// Set ID from embedded SoftDeleteModel
		if id := getString(pbRecord, "id"); id != "" {
			user.ID = id
		}

		// Map role
		role := getString(pbRecord, "role")
		if role == "" {
			role = "client"
		}
		user.Role = users.UserRole(role)

		// Map password (if exists)
		if passwordHash := getString(pbRecord, "passwordHash"); passwordHash != "" {
			user.PasswordHash = passwordHash
		} else {
			// Set default password if missing
			user.PasswordHash = "$2a$10$defaultpasswordhash"
			log.Printf("Warning: User %s has no password hash, setting default", user.Email)
		}

		// Map optional fields
		user.Phone = getString(pbRecord, "phone")
		user.AvatarURL = getString(pbRecord, "avatarUrl")
		user.Bio = getString(pbRecord, "bio")
		user.IsEmailVerified = getBool(pbRecord, "emailVerified")

		// Parse timestamps
		if created := getString(pbRecord, "created"); created != "" {
			if t, err := time.Parse(time.RFC3339, created); err == nil {
				user.CreatedAt = t
			}
		}
		if updated := getString(pbRecord, "updated"); updated != "" {
			if t, err := time.Parse(time.RFC3339, updated); err == nil {
				user.UpdatedAt = t
			}
		}

		// Check for soft delete
		if deleted := getString(pbRecord, "deleted"); deleted != "" {
			if t, err := time.Parse(time.RFC3339, deleted); err == nil {
				user.DeletedAt = gorm.DeletedAt{Time: t, Valid: true}
			}
		}

		// Insert user
		if err := db.Create(&user).Error; err != nil {
			log.Printf("Error creating user %s: %v", user.Email, err)
		}
	}
}

func migrateProjects(db *gorm.DB, records []json.RawMessage) {
	for _, recordData := range records {
		var pbRecord map[string]interface{}
		if err := json.Unmarshal(recordData, &pbRecord); err != nil {
			log.Printf("Error parsing project record: %v", err)
			continue
		}

		project := projects.Project{
			ClientID:    getString(pbRecord, "clientId"),
			Title:       getString(pbRecord, "title"),
			Description: getString(pbRecord, "description"),
		}
		// Set ID from embedded SoftDeleteModel
		if id := getString(pbRecord, "id"); id != "" {
			project.ID = id
		}

		// Map type
		projectType := getString(pbRecord, "type")
		if projectType == "" {
			projectType = "remote"
		}
		project.Type = projects.ProjectType(projectType)

		// Map status
		status := getString(pbRecord, "status")
		if status == "" {
			status = "draft"
		}
		project.Status = projects.ProjectStatus(status)

		// Map optional fields
		if budget := getFloat64(pbRecord, "budget"); budget != nil {
			project.Budget = *budget
		}
		project.Currency = getString(pbRecord, "currency")
		if project.Currency == "" {
			project.Currency = "USD"
		}
		project.Category = getString(pbRecord, "category")
		project.Location = getString(pbRecord, "location")

		// Map freelancer ID
		if freelancerID := getString(pbRecord, "freelancerId"); freelancerID != "" {
			project.FreelancerID = &freelancerID
		}

		// Parse timestamps
		if created := getString(pbRecord, "created"); created != "" {
			if t, err := time.Parse(time.RFC3339, created); err == nil {
				project.CreatedAt = t
			}
		}
		if updated := getString(pbRecord, "updated"); updated != "" {
			if t, err := time.Parse(time.RFC3339, updated); err == nil {
				project.UpdatedAt = t
			}
		}

		// Insert project
		if err := db.Create(&project).Error; err != nil {
			log.Printf("Error creating project %s: %v", project.Title, err)
		}
	}
}

func migrateProposals(db *gorm.DB, records []json.RawMessage) {
	for _, recordData := range records {
		var pbRecord map[string]interface{}
		if err := json.Unmarshal(recordData, &pbRecord); err != nil {
			log.Printf("Error parsing proposal record: %v", err)
			continue
		}

		proposal := proposals.Proposal{
			ProjectID:  getString(pbRecord, "projectId"),
			SenderID:   getString(pbRecord, "senderId"),
			ReceiverID: getString(pbRecord, "receiverId"),
			Message:    getString(pbRecord, "message"),
		}
		// Set ID from embedded SoftDeleteModel
		if id := getString(pbRecord, "id"); id != "" {
			proposal.ID = id
		}

		// Map status
		status := getString(pbRecord, "status")
		if status == "" {
			status = "sent"
		}
		proposal.Status = proposals.ProposalStatus(status)

		// Map optional fields
		if price := getFloat64(pbRecord, "proposedPrice"); price != nil {
			proposal.ProposedPrice = *price
		}
		proposal.Currency = getString(pbRecord, "currency")
		if proposal.Currency == "" {
			proposal.Currency = "USD"
		}
		if days := getInt(pbRecord, "estimatedDays"); days != nil {
			proposal.EstimatedDays = *days
		}

		// Parse timestamps
		if created := getString(pbRecord, "created"); created != "" {
			if t, err := time.Parse(time.RFC3339, created); err == nil {
				proposal.CreatedAt = t
			}
		}

		// Insert proposal
		if err := db.Create(&proposal).Error; err != nil {
			log.Printf("Error creating proposal: %v", err)
		}
	}
}

func migrateMilestones(db *gorm.DB, records []json.RawMessage) {
	for _, recordData := range records {
		var pbRecord map[string]interface{}
		if err := json.Unmarshal(recordData, &pbRecord); err != nil {
			log.Printf("Error parsing milestone record: %v", err)
			continue
		}

		milestone := milestones.Milestone{
			ProjectID: getString(pbRecord, "projectId"),
			Title:     getString(pbRecord, "title"),
		}
		// Set ID from embedded SoftDeleteModel
		if id := getString(pbRecord, "id"); id != "" {
			milestone.ID = id
		}

		// Map status
		status := getString(pbRecord, "status")
		if status == "" {
			status = "pending"
		}
		milestone.Status = milestones.MilestoneStatus(status)

		// Map optional fields
		milestone.Description = getString(pbRecord, "description")
		if amount := getFloat64(pbRecord, "amount"); amount != nil {
			milestone.Amount = *amount
		}
		milestone.Currency = getString(pbRecord, "currency")
		if milestone.Currency == "" {
			milestone.Currency = "USD"
		}
		if order := getInt(pbRecord, "order"); order != nil {
			milestone.Order = *order
		}

		// Parse timestamps
		if created := getString(pbRecord, "created"); created != "" {
			if t, err := time.Parse(time.RFC3339, created); err == nil {
				milestone.CreatedAt = t
			}
		}

		// Insert milestone
		if err := db.Create(&milestone).Error; err != nil {
			log.Printf("Error creating milestone: %v", err)
		}
	}
}

// Helper functions
func getString(m map[string]interface{}, key string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func getBool(m map[string]interface{}, key string) bool {
	if val, ok := m[key]; ok {
		if b, ok := val.(bool); ok {
			return b
		}
	}
	return false
}

func getFloat64(m map[string]interface{}, key string) *float64 {
	if val, ok := m[key]; ok {
		if f, ok := val.(float64); ok {
			return &f
		}
	}
	return nil
}

func getInt(m map[string]interface{}, key string) *int {
	if val, ok := m[key]; ok {
		if f, ok := val.(float64); ok {
			i := int(f)
			return &i
		}
	}
	return nil
}

