package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/yohannesmulat/freelance-platform-backend/internal/auth"
	"github.com/yohannesmulat/freelance-platform-backend/internal/chat"
	"github.com/yohannesmulat/freelance-platform-backend/internal/config"
	"github.com/yohannesmulat/freelance-platform-backend/internal/milestones"
	"github.com/yohannesmulat/freelance-platform-backend/internal/projects"
	"github.com/yohannesmulat/freelance-platform-backend/internal/proposals"
	"github.com/yohannesmulat/freelance-platform-backend/internal/users"
	"github.com/yohannesmulat/freelance-platform-backend/internal/video"
	"github.com/yohannesmulat/freelance-platform-backend/pkg/middleware"
)

func main() {
	// Load configuration
	config.LoadConfig()

	// Initialize database
	if err := config.InitDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Run migrations
	if err := runMigrations(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize Redis for rate limiting
	redisClient := initRedis()

	// Initialize repositories
	userRepo := users.NewRepository()
	projectRepo := projects.NewRepository()
	proposalRepo := proposals.NewRepository()
	milestoneRepo := milestones.NewRepository()

	// Initialize services
	authService := auth.NewService(userRepo)
	chatService, err := chat.NewService(userRepo)
	if err != nil {
		log.Printf("Warning: GetStream chat service not initialized: %v", err)
		chatService = nil
	}
	videoService, err := video.NewService()
	if err != nil {
		log.Printf("Warning: GetStream video service not initialized: %v", err)
		videoService = nil
	}

	// Initialize handlers
	authHandler := auth.NewHandler(authService)
	projectHandler := projects.NewHandler(projectRepo)
	proposalHandler := proposals.NewHandler(proposalRepo, projectRepo, userRepo)
	milestoneHandler := milestones.NewHandler(milestoneRepo, projectRepo)

	var chatHandler *chat.Handler
	var videoHandler *video.Handler
	if chatService != nil {
		chatHandler = chat.NewHandler(chatService, projectRepo, userRepo)
	}
	if videoService != nil {
		videoHandler = video.NewHandler(videoService, projectRepo, userRepo)
	}

	// Setup router
	router := setupRouter(
		authHandler,
		projectHandler,
		proposalHandler,
		milestoneHandler,
		chatHandler,
		videoHandler,
		authService,
		userRepo,
		redisClient,
	)

	// Start server
	srv := &http.Server{
		Addr:    ":" + config.AppConfig.ServerPort,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", config.AppConfig.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func setupRouter(
	authHandler *auth.Handler,
	projectHandler *projects.Handler,
	proposalHandler *proposals.Handler,
	milestoneHandler *milestones.Handler,
	chatHandler *chat.Handler,
	videoHandler *video.Handler,
	authService *auth.Service,
	userRepo *users.Repository,
	redisClient *redis.Client,
) *gin.Engine {
	if config.AppConfig.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())

	// CORS middleware - must be before other middleware
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173"}, // Vite default ports
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization", "accept", "origin", "Cache-Control", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.ErrorLoggerMiddleware())
	router.Use(middleware.RateLimitMiddleware(redisClient, config.AppConfig.RateLimitRPS))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API routes
	api := router.Group("/api")
	{
		// Auth routes (public)
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(authService, userRepo))
		{
			// Projects
			projectsGroup := protected.Group("/projects")
			{
				projectsGroup.POST("", projectHandler.CreateProject)
				projectsGroup.GET("", projectHandler.ListProjects)
				projectsGroup.GET("/my", projectHandler.ListMyProjects)

				// Project proposals (must be before /:id routes to avoid conflict)
				projectsGroup.GET("/:id/proposals", proposalHandler.ListProposalsByProject)

				// Project milestones (must be before /:id routes to avoid conflict)
				projectsGroup.GET("/:id/milestones", milestoneHandler.ListMilestonesByProject)

				// Project CRUD (must be last to avoid conflicts)
				projectsGroup.GET("/:id", projectHandler.GetProject)
				projectsGroup.PUT("/:id", projectHandler.UpdateProject)
				projectsGroup.DELETE("/:id", projectHandler.DeleteProject)
			}

			// Proposals
			proposalsGroup := protected.Group("/proposals")
			{
				proposalsGroup.POST("", proposalHandler.CreateProposal)
				proposalsGroup.GET("/my", proposalHandler.ListMyProposals)
				proposalsGroup.GET("/:id", proposalHandler.GetProposal)
				proposalsGroup.PUT("/:id/status", proposalHandler.UpdateProposalStatus)
			}

			// Milestones
			milestonesGroup := protected.Group("/milestones")
			{
				milestonesGroup.POST("", milestoneHandler.CreateMilestone)
				milestonesGroup.GET("/:id", milestoneHandler.GetMilestone)
				milestonesGroup.PUT("/:id", milestoneHandler.UpdateMilestone)
				milestonesGroup.DELETE("/:id", milestoneHandler.DeleteMilestone)
			}

			// Chat (if service is available)
			if chatHandler != nil {
				chatGroup := protected.Group("/chat")
				{
					chatGroup.POST("/channels", chatHandler.CreateChannel)
					chatGroup.GET("/channels/:channel_id/token", chatHandler.GetChannelToken)
					chatGroup.GET("/channels/:channel_id/messages", chatHandler.GetMessages)
					chatGroup.POST("/messages", chatHandler.SendMessage)
				}
			}

			// Video/Audio calls (if service is available)
			if videoHandler != nil {
				callsGroup := protected.Group("/calls")
				{
					callsGroup.POST("", videoHandler.CreateCall)
					callsGroup.GET("/:call_id", videoHandler.GetCall)
					callsGroup.GET("/:call_id/token", videoHandler.GetCallToken)
					callsGroup.POST("/:call_id/end", videoHandler.EndCall)
				}
			}
		}
	}

	return router
}

func runMigrations() error {
	// Run GORM auto migrations
	if err := config.DB.AutoMigrate(
		&users.User{},
		&projects.Project{},
		&proposals.Proposal{},
		&milestones.Milestone{},
		&chat.ChatMessage{},
		&chat.ChatChannel{},
	); err != nil {
		return err
	}

	// Run custom SQL migrations for partial unique indexes
	// This ensures unique constraints only apply to non-null values
	migrationSQL := `
		-- Drop existing unique indexes if they exist
		DROP INDEX IF EXISTS idx_users_get_stream_user_id;
		DROP INDEX IF EXISTS idx_projects_get_stream_channel_id;
		
		-- Create partial unique indexes (only for non-null values)
		CREATE UNIQUE INDEX IF NOT EXISTS idx_users_get_stream_user_id 
		ON users(get_stream_user_id) 
		WHERE get_stream_user_id IS NOT NULL AND get_stream_user_id != '';
		
		CREATE UNIQUE INDEX IF NOT EXISTS idx_projects_get_stream_channel_id 
		ON projects(get_stream_channel_id) 
		WHERE get_stream_channel_id IS NOT NULL AND get_stream_channel_id != '';
	`

	if err := config.DB.Exec(migrationSQL).Error; err != nil {
		log.Printf("Warning: Could not create partial unique indexes: %v", err)
		// Don't fail the migration, just log the warning
	}

	return nil
}

func initRedis() *redis.Client {
	opt, err := redis.ParseURL(config.AppConfig.RedisURL)
	if err != nil {
		log.Printf("Warning: Failed to parse Redis URL, using default: %v", err)
		opt = &redis.Options{
			Addr: "localhost:6379",
		}
	}

	client := redis.NewClient(opt)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("Warning: Redis not available, rate limiting may not work: %v", err)
	}

	return client
}
