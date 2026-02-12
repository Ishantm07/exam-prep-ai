package handlers

import (
	"log"
	"net/http"

	"github.com/examprep-ai/backend/internal/database"
	"github.com/examprep-ai/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type VideoHandler struct{}

func NewVideoHandler() *VideoHandler {
	return &VideoHandler{}
}

// ListVideos handles listing videos with filters
func (h *VideoHandler) ListVideos(c *gin.Context) {
	var videos []models.Video
	query := database.DB.Model(&models.Video{}).Where("is_active = ?", true)

	// Filter by Exam Type (via Subject)
	if examType := c.Query("exam_type"); examType != "" {
		query = query.Joins("JOIN subjects ON subjects.id = videos.subject_id").
			Joins("JOIN exam_categories ON exam_categories.id = subjects.exam_category_id").
			Where("LOWER(exam_categories.code) = LOWER(?)", examType)
	}

	// Filter by Subject
	if subject := c.Query("subject"); subject != "" {
		// Handle both subject ID and name for flexibility
		// Use ILIKE (Postgres) or LOWER() for case-insensitive matching
		query = query.Joins("JOIN subjects s ON s.id = videos.subject_id").
			Where("LOWER(s.name) = LOWER(?) OR LOWER(s.code) = LOWER(?)", subject, subject)
	}

	// Filter by Difficulty
	if difficulty := c.Query("difficulty"); difficulty != "" && difficulty != "all" {
		query = query.Where("difficulty_level = ?", difficulty)
	}

	// Search by Title or Description
	if search := c.Query("search"); search != "" {
		searchLike := "%" + search + "%"
		query = query.Where("title ILIKE ? OR description ILIKE ?", searchLike, searchLike)
	}

	// Preload relationship for display
	query = query.Preload("Subject").Preload("Subject.ExamCategory")

	if err := query.Find(&videos).Error; err != nil {
		log.Printf("Error listing videos: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch videos"})
		return
	}

	c.JSON(http.StatusOK, videos)
}

// GetVideo handles fetching a single video
func (h *VideoHandler) GetVideo(c *gin.Context) {
	id := c.Param("id")
	var video models.Video

	if err := database.DB.Preload("Subject").First(&video, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		return
	}

	// Increment view count (async to not block response)
	go func() {
		database.DB.Model(&video).UpdateColumn("view_count", gorm.Expr("view_count + ?", 1))
	}()

	c.JSON(http.StatusOK, video)
}

// GetVideoStats returns statistics for videos
func (h *VideoHandler) GetVideoStats(c *gin.Context) {
	var stats struct {
		TotalVideos int64 `json:"total_videos"`
		TotalViews  int64 `json:"total_views"`
	}

	database.DB.Model(&models.Video{}).Count(&stats.TotalVideos)
	database.DB.Model(&models.Video{}).Select("COALESCE(SUM(view_count), 0)").Scan(&stats.TotalViews)

	c.JSON(http.StatusOK, stats)
}
