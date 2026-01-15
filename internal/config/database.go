package config

import (
	"log"
	"net/url"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDatabase() error {
	var err error
	
	dbLogger := logger.Default
	if AppConfig.Environment == "production" {
		dbLogger = logger.Default.LogMode(logger.Silent)
	}

	// Clean database URL - remove invalid parameters that PostgreSQL doesn't recognize
	dbURL := cleanDatabaseURL(AppConfig.DatabaseURL)
	
	DB, err = gorm.Open(postgres.Open(dbURL), &gorm.Config{
		Logger: dbLogger,
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	
	if err != nil {
		return err
	}

	// Get underlying sql.DB to configure connection pool
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("Database connection established")
	return nil
}

func MigrateDatabase() error {
	log.Println("Running database migrations...")
	
	// Import models here to avoid circular dependencies
	// Models will be imported in main.go
	
	return nil
}

// cleanDatabaseURL removes invalid parameters from PostgreSQL connection string
func cleanDatabaseURL(dbURL string) string {
	// Parse the URL
	parsedURL, err := url.Parse(dbURL)
	if err != nil {
		// If parsing fails, return original URL
		return dbURL
	}

	// Get query parameters
	query := parsedURL.Query()
	
	// Remove invalid parameters that PostgreSQL doesn't recognize
	invalidParams := []string{"schema"}
	for _, param := range invalidParams {
		if query.Has(param) {
			query.Del(param)
			log.Printf("Warning: Removed invalid parameter '%s' from database URL", param)
		}
	}
	
	// Rebuild URL
	parsedURL.RawQuery = query.Encode()
	cleanedURL := parsedURL.String()
	
	// If URL doesn't have sslmode, add it
	if !strings.Contains(cleanedURL, "sslmode") {
		if strings.Contains(cleanedURL, "?") {
			cleanedURL += "&sslmode=disable"
		} else {
			cleanedURL += "?sslmode=disable"
		}
	}
	
	return cleanedURL
}

