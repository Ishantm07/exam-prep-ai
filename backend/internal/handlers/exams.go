package handlers

import (
	"net/http"
	"strconv"

	"github.com/examprep-ai/backend/internal/database"
	"github.com/examprep-ai/backend/internal/models"
	"github.com/examprep-ai/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ExamHandler struct{}

func NewExamHandler() *ExamHandler {
	return &ExamHandler{}
}

// ListExams returns all exam categories
func (h *ExamHandler) ListExams(c *gin.Context) {
	var exams []models.ExamCategory
	
	query := database.DB.Where("is_active = ?", true).Order("display_order ASC")
	
	if err := query.Find(&exams).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch exam categories")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Exam categories retrieved successfully", exams)
}

// GetExam returns a specific exam category with its subjects
func (h *ExamHandler) GetExam(c *gin.Context) {
	examID := c.Param("id")
	
	id, err := strconv.ParseUint(examID, 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid exam ID")
		return
	}

	var exam models.ExamCategory
	if err := database.DB.Preload("Subjects", "is_active = ?", true).
		Where("id = ? AND is_active = ?", id, true).
		First(&exam).Error; err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Exam category not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Exam category retrieved successfully", exam)
}

// GetSubjects returns subjects for a specific exam
func (h *ExamHandler) GetSubjects(c *gin.Context) {
	examID := c.Param("id")
	
	id, err := strconv.ParseUint(examID, 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid exam ID")
		return
	}

	var subjects []models.Subject
	if err := database.DB.Preload("Topics", func(db *gorm.DB) *gorm.DB {
		return db.Order("display_order ASC")
	}).Where("exam_category_id = ? AND is_active = ?", id, true).
		Order("display_order ASC").
		Find(&subjects).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch subjects")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Subjects retrieved successfully", subjects)
}
