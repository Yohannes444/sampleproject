package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL     string
	JWTSecret       string
	JWTExpiration   int
	GetStreamAPIKey string
	GetStreamSecret string
	GetStreamAppID  string
	RedisURL        string
	ServerPort      string
	Environment     string
	RateLimitRPS    int
}

var AppConfig *Config

func LoadConfig() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	AppConfig = &Config{
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://yohannes:09876@localhost:5432/freelance_db"),
		JWTSecret:       getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		JWTExpiration:   getEnvAsInt("JWT_EXPIRATION_HOURS", 24),
		GetStreamAPIKey: getEnv("GETSTREAM_API_KEY", "s3pbac5cqumn"),
		GetStreamSecret: getEnv("GETSTREAM_SECRET", "9jptbmtu4nkf8e9gqzrkc9vjhwkq5yu89g6zv3784favvxbxta6ww2hcutymzm6d"),
		GetStreamAppID:  getEnv("GETSTREAM_APP_ID", "1480478"),
		RedisURL:        getEnv("REDIS_URL", "redis://localhost:6379"),
		ServerPort:      getEnv("PORT", "8080"),
		Environment:     getEnv("ENVIRONMENT", "development"),
		RateLimitRPS:    getEnvAsInt("RATE_LIMIT_RPS", 100),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	intValue, err := strconv.Atoi(value)
	if err != nil {
		log.Printf("Warning: Invalid integer value for %s: %s, using default: %d", key, value, defaultValue)
		return defaultValue
	}
	return intValue
}
