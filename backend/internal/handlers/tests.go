package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/examprep-ai/backend/internal/database"
	"github.com/examprep-ai/backend/internal/middleware"
	"github.com/examprep-ai/backend/internal/models"
	"github.com/examprep-ai/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TestHandler struct{}

func NewTestHandler() *TestHandler {
	return &TestHandler{}
}

// StartTestRequest represents the request to start a new test
type StartTestRequest struct {
	ExamCategoryID  uint   `json:"exam_category_id" binding:"required"`
	SubjectID       *uint  `json:"subject_id"`
	DifficultyLevel string `json:"difficulty_level"`
	QuestionCount   int    `json:"question_count" binding:"required,min=1,max=100"`
}

// SubmitAnswerRequest represents submitting an answer
type SubmitAnswerRequest struct {
	QuestionID       uuid.UUID `json:"question_id" binding:"required"`
	UserAnswer       *int      `json:"user_answer"`
	TimeTakenSeconds int       `json:"time_taken_seconds"`
	MarkedForReview  bool      `json:"marked_for_review"`
}

// SubmitTestRequest represents submitting the entire test
type SubmitTestRequest struct {
	Answers []SubmitAnswerRequest `json:"answers" binding:"required"`
}

// StartTest creates a new test attempt
func (h *TestHandler) StartTest(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var req StartTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Build query for questions
	query := database.DB.Model(&models.Question{}).
		Where("is_active = ?", true)

	// Filter by subject if provided
	if req.SubjectID != nil {
		query = query.Where("subject_id = ?", *req.SubjectID)
	} else {
		// Get all subjects for this exam category
		var subjects []models.Subject
		database.DB.Where("exam_category_id = ?", req.ExamCategoryID).Find(&subjects)

		var subjectIDs []uint
		for _, s := range subjects {
			subjectIDs = append(subjectIDs, s.ID)
		}
		query = query.Where("subject_id IN ?", subjectIDs)
	}

	// Filter by difficulty if provided
	if req.DifficultyLevel != "" {
		query = query.Where("difficulty_level = ?", req.DifficultyLevel)
	}

	// Get random questions
	var questions []models.Question
	if err := query.Order("RANDOM()").Limit(req.QuestionCount).Find(&questions).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate test")
		return
	}

	if len(questions) < req.QuestionCount {
		utils.ErrorResponse(c, http.StatusBadRequest, "Not enough questions available for the selected criteria")
		return
	}

	// Calculate time limit (1 minute per question)
	timeLimitSeconds := req.QuestionCount * 60

	// Create test attempt
	testAttempt := models.TestAttempt{
		UserID:           userID,
		ExamCategoryID:   req.ExamCategoryID,
		SubjectID:        req.SubjectID,
		DifficultyLevel:  req.DifficultyLevel,
		TotalQuestions:   req.QuestionCount,
		TimeLimitSeconds: timeLimitSeconds,
		Status:           "in_progress",
		StartedAt:        time.Now(),
	}

	if err := database.DB.Create(&testAttempt).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create test attempt")
		return
	}

	// Return test details with questions
	response := map[string]interface{}{
		"test_id":            testAttempt.ID,
		"questions":          questions,
		"total_questions":    req.QuestionCount,
		"time_limit_seconds": timeLimitSeconds,
		"started_at":         testAttempt.StartedAt,
	}

	utils.SuccessResponse(c, http.StatusCreated, "Test started successfully", response)
}

// SubmitTest submits the completed test
func (h *TestHandler) SubmitTest(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	testID := c.Param("id")
	testUUID, err := uuid.Parse(testID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid test ID")
		return
	}

	var req SubmitTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Get test attempt
	var testAttempt models.TestAttempt
	if err := database.DB.Where("id = ? AND user_id = ?", testUUID, userID).First(&testAttempt).Error; err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Test attempt not found")
		return
	}

	if testAttempt.Status == "completed" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Test already submitted")
		return
	}

	// Process answers and calculate score
	var correctAnswers, wrongAnswers, unanswered int
	var totalMarks float64

	for _, answer := range req.Answers {
		var question models.Question
		if err := database.DB.Where("id = ?", answer.QuestionID).First(&question).Error; err != nil {
			continue
		}

		var isCorrect bool
		var marksObtained float64

		if answer.UserAnswer != nil {
			if *answer.UserAnswer == question.CorrectAnswer {
				isCorrect = true
				correctAnswers++
				marksObtained = float64(question.MarksPositive)
			} else {
				wrongAnswers++
				marksObtained = float64(question.MarksNegative)
			}
			totalMarks += marksObtained
		} else {
			unanswered++
		}

		// Save test response
		testResponse := models.TestResponse{
			TestAttemptID:    testUUID,
			QuestionID:       answer.QuestionID,
			UserAnswer:       answer.UserAnswer,
			IsCorrect:        isCorrect,
			MarksObtained:    marksObtained,
			TimeTakenSeconds: answer.TimeTakenSeconds,
			MarkedForReview:  answer.MarkedForReview,
		}

		if answer.UserAnswer != nil {
			now := time.Now()
			testResponse.AnsweredAt = &now
		}

		database.DB.Create(&testResponse)
	}

	// Calculate percentage
	maxMarks := float64(testAttempt.TotalQuestions * 4) // Assuming 4 marks per question
	percentage := (totalMarks / maxMarks) * 100
	if percentage < 0 {
		percentage = 0
	}

	// Update test attempt
	now := time.Now()
	testAttempt.CompletedAt = &now
	testAttempt.Status = "completed"
	testAttempt.AttemptedQuestions = correctAnswers + wrongAnswers
	testAttempt.CorrectAnswers = correctAnswers
	testAttempt.WrongAnswers = wrongAnswers
	testAttempt.Unanswered = unanswered
	testAttempt.TotalMarks = totalMarks
	testAttempt.Percentage = percentage
	testAttempt.TimeTakenSeconds = int(now.Sub(testAttempt.StartedAt).Seconds())

	database.DB.Save(&testAttempt)

	// Prepare response
	response := map[string]interface{}{
		"test_id":             testAttempt.ID,
		"total_questions":     testAttempt.TotalQuestions,
		"attempted_questions": testAttempt.AttemptedQuestions,
		"correct_answers":     correctAnswers,
		"wrong_answers":       wrongAnswers,
		"unanswered":          unanswered,
		"total_marks":         totalMarks,
		"percentage":          percentage,
		"time_taken_seconds":  testAttempt.TimeTakenSeconds,
	}

	utils.SuccessResponse(c, http.StatusOK, "Test submitted successfully", response)
}

// GetTest returns test details
func (h *TestHandler) GetTest(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	testID := c.Param("id")
	testUUID, err := uuid.Parse(testID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid test ID")
		return
	}

	var testAttempt models.TestAttempt
	if err := database.DB.Preload("ExamCategory").Preload("Subject").
		Where("id = ? AND user_id = ?", testUUID, userID).
		First(&testAttempt).Error; err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Test attempt not found")
		return
	}

	// Get test responses if completed
	var responses []models.TestResponse
	if testAttempt.Status == "completed" {
		database.DB.Preload("Question").Where("test_attempt_id = ?", testUUID).Find(&responses)
	}

	response := map[string]interface{}{
		"test":      testAttempt,
		"responses": responses,
	}

	utils.SuccessResponse(c, http.StatusOK, "Test retrieved successfully", response)
}

// ListTests returns user's test history
func (h *TestHandler) ListTests(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	query := database.DB.Model(&models.TestAttempt{}).Where("user_id = ?", userID)

	// Filter by status
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	// Count total
	var total int64
	query.Count(&total)

	// Get paginated results
	var tests []models.TestAttempt
	offset := (page - 1) * pageSize
	if err := query.Preload("ExamCategory").Preload("Subject").
		Order("started_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&tests).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch tests")
		return
	}

	pagination := utils.CalculatePagination(page, pageSize, total)
	utils.PaginatedSuccessResponse(c, http.StatusOK, "Tests retrieved successfully", tests, pagination)
}

// Helper to parse options from JSONB
func parseOptions(optionsJSON string) []string {
	var options []string
	json.Unmarshal([]byte(optionsJSON), &options)
	return options
}
