package handlers

import (
	"net/http"
	"strings"

	"github.com/examprep-ai/backend/internal/database"
	"github.com/examprep-ai/backend/internal/models"
	"github.com/examprep-ai/backend/internal/utils"
	"github.com/gin-gonic/gin"
)

// SyllabusHandler handles syllabus related operations
type SyllabusHandler struct{}

// NewSyllabusHandler creates a new SyllabusHandler
func NewSyllabusHandler() *SyllabusHandler {
	return &SyllabusHandler{}
}

// ListSyllabus returns a list of syllabus documents
func (h *SyllabusHandler) ListSyllabus(c *gin.Context) {
	var documents []models.SyllabusDocument
	db := database.GetDB()

	query := db.Model(&models.SyllabusDocument{}).Where("syllabus_documents.is_active = ?", true)

	// Filters
	if examCode := c.Query("exam"); examCode != "" {
		// Join with exam_categories to filter by code
		query = query.Joins("JOIN exam_categories ON syllabus_documents.exam_category_id = exam_categories.id").
			Where("exam_categories.code = ?", strings.ToLower(examCode))
	}

	if subjectID := c.Query("subject_id"); subjectID != "" {
		query = query.Where("syllabus_documents.subject_id = ?", subjectID)
	}

	if year := c.Query("year"); year != "" {
		query = query.Where("syllabus_documents.year = ?", year)
	}

	if search := c.Query("search"); search != "" {
		search = "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(syllabus_documents.title) LIKE ?", search)
	}

	// Preload relationships
	query = query.Preload("ExamCategory").Preload("Subject")

	if err := query.Find(&documents).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch syllabus documents")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Syllabus documents fetched successfully", documents)
}

// GetSyllabus returns a specific syllabus document
func (h *SyllabusHandler) GetSyllabus(c *gin.Context) {
	id := c.Param("id")
	var document models.SyllabusDocument

	if err := database.GetDB().Preload("ExamCategory").Preload("Subject").First(&document, "id = ?", id).Error; err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Syllabus document not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Syllabus document fetched successfully", document)
}
