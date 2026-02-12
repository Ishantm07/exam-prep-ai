package handlers

import (
	"net/http"

	"github.com/examprep-ai/backend/internal/database"
	"github.com/examprep-ai/backend/internal/middleware"
	"github.com/examprep-ai/backend/internal/models"
	"github.com/examprep-ai/backend/internal/utils"
	"github.com/gin-gonic/gin"
)

type ProgressHandler struct{}

func NewProgressHandler() *ProgressHandler {
	return &ProgressHandler{}
}

// RecentActivityItem represents a recent user activity
type RecentActivityItem struct {
	ID              string  `json:"id"`
	Type            string  `json:"type"` // "test", "material", "video"
	ExamCategory    string  `json:"exam_category"`
	Subject         string  `json:"subject"`
	ScorePercentage float64 `json:"score_percentage"`
	CreatedAt       string  `json:"created_at"`
}

// DailyActivityStat represents activity count for a specific date
type DailyActivityStat struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// DashboardStats represents user dashboard statistics
type DashboardStats struct {
	TotalTests        int64                `json:"total_tests"`
	AverageScore      float64              `json:"average_score"`
	HighestScore      float64              `json:"highest_score"`
	MaterialsRead     int64                `json:"materials_read"`
	VideosWatched     int64                `json:"videos_watched"`
	CurrentStreak     int                  `json:"current_streak"`
	LongestStreak     int                  `json:"longest_streak"`
	TotalAchievements int64                `json:"total_achievements"`
	RecentActivity    []RecentActivityItem `json:"recent_activity"`
	DailyActivity     []DailyActivityStat  `json:"daily_activity"`
}

// SubjectPerformance represents performance in a subject
type SubjectPerformance struct {
	SubjectID    uint    `json:"subject_id"`
	SubjectName  string  `json:"subject_name"`
	TestsTaken   int64   `json:"tests_taken"`
	AverageScore float64 `json:"average_score"`
	HighestScore float64 `json:"highest_score"`
}

// GetDashboard returns user dashboard statistics
func (h *ProgressHandler) GetDashboard(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var stats DashboardStats

	// Total tests and scores
	var testStats struct {
		Count    int64
		AvgScore float64
		MaxScore float64
	}
	database.DB.Model(&models.TestAttempt{}).
		Where("user_id = ? AND status = ?", userID, "completed").
		Select("COUNT(*) as count, AVG(percentage) as avg_score, MAX(percentage) as max_score").
		Scan(&testStats)

	stats.TotalTests = testStats.Count
	stats.AverageScore = testStats.AvgScore
	stats.HighestScore = testStats.MaxScore

	// Materials read
	database.DB.Model(&models.UserMaterialProgress{}).
		Where("user_id = ? AND is_completed = ?", userID, true).
		Count(&stats.MaterialsRead)

	// Videos watched
	database.DB.Model(&models.UserVideoHistory{}).
		Where("user_id = ?", userID).
		Count(&stats.VideosWatched)

	// Study streak
	var streak models.UserStudyStreak
	if err := database.DB.Where("user_id = ?", userID).First(&streak).Error; err == nil {
		stats.CurrentStreak = streak.CurrentStreak
		stats.LongestStreak = streak.LongestStreak
	}

	// Achievements
	database.DB.Model(&models.UserAchievement{}).
		Where("user_id = ?", userID).
		Count(&stats.TotalAchievements)

	// Recent Activity (Last 10 completed tests)
	// In a real app, this would union tests, materials, and videos. For now, we focus on tests.
	rows, err := database.DB.Table("test_attempts").
		Select("test_attempts.id, 'test' as type, exam_categories.code as exam_category, subjects.name as subject, test_attempts.percentage as score_percentage, test_attempts.completed_at as created_at").
		Joins("JOIN exam_categories ON test_attempts.exam_category_id = exam_categories.id").
		Joins("LEFT JOIN subjects ON test_attempts.subject_id = subjects.id").
		Where("test_attempts.user_id = ? AND test_attempts.status = ?", userID, "completed").
		Order("test_attempts.completed_at DESC").
		Limit(10).
		Rows()

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var item RecentActivityItem
			var subjectName *string // Handle null subject
			if err := rows.Scan(&item.ID, &item.Type, &item.ExamCategory, &subjectName, &item.ScorePercentage, &item.CreatedAt); err == nil {
				if subjectName != nil {
					item.Subject = *subjectName
				} else {
					item.Subject = "General"
				}
				stats.RecentActivity = append(stats.RecentActivity, item)
			}
		}
	} else {
		// Initialize empty slice if query fails or no rows
		stats.RecentActivity = []RecentActivityItem{}
	}

	// Daily Activity (Last 14 days)
	// Postgres query to group by date
	dailyRows, err := database.DB.Raw(`
		SELECT TO_CHAR(date_trunc('day', completed_at), 'YYYY-MM-DD') as date, COUNT(*) as count
		FROM test_attempts
		WHERE user_id = ? AND status = 'completed' AND completed_at >= NOW() - INTERVAL '14 days'
		GROUP BY 1
		ORDER BY 1 ASC
	`, userID).Rows()

	if err == nil {
		defer dailyRows.Close()
		for dailyRows.Next() {
			var item DailyActivityStat
			if err := dailyRows.Scan(&item.Date, &item.Count); err == nil {
				stats.DailyActivity = append(stats.DailyActivity, item)
			}
		}
	} else {
		stats.DailyActivity = []DailyActivityStat{}
	}

	utils.SuccessResponse(c, http.StatusOK, "Dashboard stats retrieved successfully", stats)
}

// GetSubjectPerformance returns subject-wise performance
func (h *ProgressHandler) GetSubjectPerformance(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var performance []SubjectPerformance

	database.DB.Table("test_attempts").
		Select("subjects.id as subject_id, subjects.name as subject_name, COUNT(test_attempts.id) as tests_taken, AVG(test_attempts.percentage) as average_score, MAX(test_attempts.percentage) as highest_score").
		Joins("JOIN subjects ON test_attempts.subject_id = subjects.id").
		Where("test_attempts.user_id = ? AND test_attempts.status = ?", userID, "completed").
		Group("subjects.id, subjects.name").
		Scan(&performance)

	utils.SuccessResponse(c, http.StatusOK, "Subject performance retrieved successfully", performance)
}

// GetAchievements returns user's achievements
func (h *ProgressHandler) GetAchievements(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var achievements []models.UserAchievement
	if err := database.DB.Preload("Achievement").
		Where("user_id = ?", userID).
		Order("earned_at DESC").
		Find(&achievements).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch achievements")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Achievements retrieved successfully", achievements)
}

// GetStreak returns study streak information
func (h *ProgressHandler) GetStreak(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var streak models.UserStudyStreak
	if err := database.DB.Where("user_id = ?", userID).First(&streak).Error; err != nil {
		// Return empty streak if not found
		streak = models.UserStudyStreak{
			UserID:        userID,
			CurrentStreak: 0,
			LongestStreak: 0,
		}
	}

	utils.SuccessResponse(c, http.StatusOK, "Streak retrieved successfully", streak)
}
