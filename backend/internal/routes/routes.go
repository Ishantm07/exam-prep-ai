package routes

import (
	"github.com/examprep-ai/backend/internal/config"
	"github.com/examprep-ai/backend/internal/handlers"
	"github.com/examprep-ai/backend/internal/middleware"
	"github.com/examprep-ai/backend/internal/services"
	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all application routes
func SetupRoutes(r *gin.Engine, cfg *config.Config) {
	// Initialize handlers
	authHandler := handlers.NewAuthHandler(cfg)
	examHandler := handlers.NewExamHandler()
	questionHandler := handlers.NewQuestionHandler()
	testHandler := handlers.NewTestHandler()
	materialHandler := handlers.NewMaterialHandler()
	videoHandler := handlers.NewVideoHandler()

	progressHandler := handlers.NewProgressHandler()

	// AI Service
	aiService := services.NewAIService(cfg)
	interviewHandler := handlers.NewInterviewHandler(aiService)
	subscriptionHandler := handlers.NewSubscriptionHandler(cfg)
	syllabusHandler := handlers.NewSyllabusHandler()

	// API v1 group
	v1 := r.Group("/api/v1")

	// Public routes
	public := v1.Group("")
	{
		// Authentication
		public.POST("/auth/signup", authHandler.Signup)
		public.POST("/auth/login", authHandler.Login)

		// Public exam info (optional - can be protected if needed)
		public.GET("/exams", examHandler.ListExams)
		public.GET("/exams/:id", examHandler.GetExam)

	}

	// Videos (public access)
	videos := public.Group("/videos")
	{
		videos.GET("", videoHandler.ListVideos)
		videos.GET("/stats", videoHandler.GetVideoStats)
		videos.GET("/:id", videoHandler.GetVideo)
	}

	// Protected routes (require authentication)
	protected := v1.Group("")
	protected.Use(middleware.AuthMiddleware(&cfg.JWT))
	{
		// Auth
		auth := protected.Group("/auth")
		{
			auth.GET("/profile", authHandler.GetProfile)
			auth.PUT("/profile", authHandler.UpdateProfile)
			auth.POST("/logout", authHandler.Logout)
		}

		// Exams & Subjects
		exams := protected.Group("/exams")
		{
			exams.GET("/:id/subjects", examHandler.GetSubjects)
		}

		// Questions
		questions := protected.Group("/questions")
		{
			questions.GET("", questionHandler.ListQuestions)
			questions.GET("/random", questionHandler.GetRandomQuestions) // New: random questions for tests
			questions.GET("/stats", questionHandler.GetQuestionStats)    // New: question statistics
			questions.GET("/:id", questionHandler.GetQuestion)
		}

		// Tests
		tests := protected.Group("/tests")
		{
			tests.POST("/start", testHandler.StartTest)
			tests.GET("", testHandler.ListTests)
			tests.GET("/:id", testHandler.GetTest)
			tests.POST("/:id/submit", testHandler.SubmitTest)
		}

		// Study Materials
		materials := protected.Group("/materials")
		{
			materials.GET("", materialHandler.ListMaterials)
			materials.GET("/stats", materialHandler.GetMaterialStats) // New: material statistics
			materials.GET("/:id", materialHandler.GetMaterial)
			materials.GET("/:id/export/pdf", materialHandler.ExportMaterialPDF)   // New: PDF export
			materials.GET("/:id/export/docx", materialHandler.ExportMaterialDOCX) // New: DOCX export
		}

		// Syllabus
		syllabus := protected.Group("/syllabus")
		{
			syllabus.GET("", syllabusHandler.ListSyllabus)
			syllabus.GET("/:id", syllabusHandler.GetSyllabus)
		}

		// Progress & Analytics
		progress := protected.Group("/progress")
		{
			progress.GET("/dashboard", progressHandler.GetDashboard)
			progress.GET("/subjects", progressHandler.GetSubjectPerformance)
			progress.GET("/achievements", progressHandler.GetAchievements)
			progress.GET("/streak", progressHandler.GetStreak)

		}

		// Interview (AI)
		interview := protected.Group("/interview")
		{
			interview.POST("/chat", interviewHandler.Chat)
		}

		// Subscription
		subscription := protected.Group("/subscription")
		{
			subscription.POST("/upgrade", subscriptionHandler.Upgrade)
		}
	}

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "ExamPrep AI API",
		})
	})
}
