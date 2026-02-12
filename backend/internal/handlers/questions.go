package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/examprep-ai/backend/internal/database"
	"github.com/examprep-ai/backend/internal/utils"
	"github.com/gin-gonic/gin"
)

type QuestionHandler struct{}

func NewQuestionHandler() *QuestionHandler {
	return &QuestionHandler{}
}

// Question represents a quiz question from database
type Question struct {
	ID           int      `json:"id"`
	ExamType     string   `json:"exam_type"`
	Subject      string   `json:"subject"`
	Question     string   `json:"question"`
	Options      []string `json:"options"`
	CorrectIndex int      `json:"correct_index"`
	Explanation  string   `json:"explanation"`
	Difficulty   string   `json:"difficulty"`
	Topics       []string `json:"topics"`
	CreatedAt    string   `json:"created_at"`
}

// ListQuestions returns questions with filters
func (h *QuestionHandler) ListQuestions(c *gin.Context) {
	// Parse pagination from existing query params to maintain compatibility
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	// Get filter parameters
	examType := c.Query("exam_type")
	subject := c.Query("subject")
	difficulty := c.Query("difficulty")

	// Build query
	query := `
		SELECT q.id, ec.code as exam_type, s.name as subject, q.question_text as question, q.options, q.correct_answer as correct_index, 
		       q.explanation, q.difficulty_level as difficulty, '[]'::jsonb as topics, q.created_at
		FROM questions q
		JOIN subjects s ON q.subject_id = s.id
		JOIN exam_categories ec ON s.exam_category_id = ec.id
		WHERE q.deleted_at IS NULL
	`
	args := []interface{}{}
	argNum := 1

	if examType != "" {
		query += ` AND ec.code = $` + strconv.Itoa(argNum)
		args = append(args, examType)
		argNum++
	}
	if subject != "" {
		query += ` AND s.name = $` + strconv.Itoa(argNum)
		args = append(args, subject)
		argNum++
	}
	if difficulty != "" {
		query += ` AND q.difficulty_level = $` + strconv.Itoa(argNum)
		args = append(args, difficulty)
		argNum++
	}

	// Get total count
	countQuery := `SELECT COUNT(*) FROM (` + query + `) AS count_query`
	var total int
	sqlDB, _ := database.DB.DB()
	if err := sqlDB.QueryRow(countQuery, args...).Scan(&total); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to count questions")
		return
	}

	// Add pagination
	query += ` ORDER BY q.created_at DESC LIMIT $` + strconv.Itoa(argNum) + ` OFFSET $` + strconv.Itoa(argNum+1)
	args = append(args, limit, offset)

	// Execute query
	rows, err := sqlDB.Query(query, args...)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch questions: "+err.Error())
		return
	}
	defer rows.Close()

	questions := []Question{}
	for rows.Next() {
		var q Question
		var optionsJSON, topicsJSON []byte

		// Note: struct fields map to JSON response, query aliases match these
		err := rows.Scan(
			&q.ID, &q.ExamType, &q.Subject, &q.Question,
			&optionsJSON, &q.CorrectIndex, &q.Explanation,
			&q.Difficulty, &topicsJSON, &q.CreatedAt,
		)
		if err != nil {
			continue
		}

		// Parse JSON arrays
		json.Unmarshal(optionsJSON, &q.Options)

		// In new schema, we don't have topics array in JSON, but we have TopicID relation.
		// For backward compat, we return empty list or could fetch topic name.
		q.Topics = []string{}

		// Ensure empty arrays instead of nil
		if q.Options == nil {
			q.Options = []string{}
		}

		questions = append(questions, q)
	}

	// Calculate pagination info
	totalPages := (total + limit - 1) / limit

	response := map[string]interface{}{
		"data": questions,
		"pagination": map[string]interface{}{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
		},
	}

	utils.SuccessResponse(c, http.StatusOK, "Questions retrieved successfully", response)
}

// GetQuestion returns a specific question by ID
func (h *QuestionHandler) GetQuestion(c *gin.Context) {
	questionID := c.Param("id")

	query := `
		SELECT q.id, ec.code as exam_type, s.name as subject, q.question_text as question, q.options, q.correct_answer as correct_index, 
		       q.explanation, q.difficulty_level as difficulty, '[]'::jsonb as topics, q.created_at
		FROM questions q
		JOIN subjects s ON q.subject_id = s.id
		JOIN exam_categories ec ON s.exam_category_id = ec.id
		WHERE q.id = $1 AND q.deleted_at IS NULL
	`

	var q Question
	var optionsJSON, topicsJSON []byte

	sqlDB, _ := database.DB.DB()
	err := sqlDB.QueryRow(query, questionID).Scan(
		&q.ID, &q.ExamType, &q.Subject, &q.Question,
		&optionsJSON, &q.CorrectIndex, &q.Explanation,
		&q.Difficulty, &topicsJSON, &q.CreatedAt,
	)

	if err == sql.ErrNoRows {
		utils.ErrorResponse(c, http.StatusNotFound, "Question not found")
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch question: "+err.Error())
		return
	}

	// Parse JSON arrays
	json.Unmarshal(optionsJSON, &q.Options)
	q.Topics = []string{} // Normalized schema compatibility

	if q.Options == nil {
		q.Options = []string{}
	}

	utils.SuccessResponse(c, http.StatusOK, "Question retrieved successfully", q)
}

// GetRandomQuestions returns random questions for a test
func (h *QuestionHandler) GetRandomQuestions(c *gin.Context) {
	examType := c.Query("exam_type")
	subject := c.Query("subject")
	difficulty := c.Query("difficulty")
	countStr := c.DefaultQuery("count", "10")

	count, _ := strconv.Atoi(countStr)
	if count < 1 || count > 50 {
		count = 10
	}

	// Build query with filters
	query := `
		SELECT q.id, ec.code as exam_type, s.name as subject, q.question_text as question, q.options, q.correct_answer as correct_index, 
		       q.explanation, q.difficulty_level as difficulty, '[]'::jsonb as topics, q.created_at
		FROM questions q
		JOIN subjects s ON q.subject_id = s.id
		JOIN exam_categories ec ON s.exam_category_id = ec.id
		WHERE q.deleted_at IS NULL
	`
	args := []interface{}{}
	argNum := 1

	if examType != "" {
		query += ` AND ec.code = $` + strconv.Itoa(argNum)
		args = append(args, examType)
		argNum++
	}
	if subject != "" {
		query += ` AND s.name = $` + strconv.Itoa(argNum)
		args = append(args, subject)
		argNum++
	}
	if difficulty != "" {
		query += ` AND q.difficulty_level = $` + strconv.Itoa(argNum)
		args = append(args, difficulty)
		argNum++
	}

	// Add random sampling and limit
	query += ` ORDER BY RANDOM() LIMIT $` + strconv.Itoa(argNum)
	args = append(args, count)

	// Execute query
	sqlDB, _ := database.DB.DB()
	rows, err := sqlDB.Query(query, args...)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch questions: "+err.Error())
		return
	}
	defer rows.Close()

	questions := []Question{}
	for rows.Next() {
		var q Question
		var optionsJSON, topicsJSON []byte

		err := rows.Scan(
			&q.ID, &q.ExamType, &q.Subject, &q.Question,
			&optionsJSON, &q.CorrectIndex, &q.Explanation,
			&q.Difficulty, &topicsJSON, &q.CreatedAt,
		)
		if err != nil {
			continue
		}

		json.Unmarshal(optionsJSON, &q.Options)
		q.Topics = []string{}

		if q.Options == nil {
			q.Options = []string{}
		}

		questions = append(questions, q)
	}

	response := map[string]interface{}{
		"data":  questions,
		"count": len(questions),
	}

	utils.SuccessResponse(c, http.StatusOK, "Random questions retrieved successfully", response)
}

// GetQuestionStats returns statistics about questions
func (h *QuestionHandler) GetQuestionStats(c *gin.Context) {
	examType := c.Query("exam_type")

	// Updated query for normalized schema (joining subjects and exam_categories)
	query := `
		SELECT 
			ec.code as exam_type,
			s.name as subject,
            s.id as subject_id,
			COUNT(*) as total,
			SUM(CASE WHEN q.difficulty_level = 'easy' THEN 1 ELSE 0 END) as easy,
			SUM(CASE WHEN q.difficulty_level = 'medium' THEN 1 ELSE 0 END) as medium,
			SUM(CASE WHEN q.difficulty_level = 'hard' THEN 1 ELSE 0 END) as hard
		FROM questions q
		JOIN subjects s ON q.subject_id = s.id
		JOIN exam_categories ec ON s.exam_category_id = ec.id
		WHERE q.deleted_at IS NULL
	`

	args := []interface{}{}
	if examType != "" {
		query += ` AND ec.code = $1`
		args = append(args, examType)
	}

	query += ` GROUP BY ec.code, s.name, s.id ORDER BY ec.code, s.name`

	sqlDB, _ := database.DB.DB()
	rows, err := sqlDB.Query(query, args...)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch stats: "+err.Error())
		return
	}
	defer rows.Close()

	stats := []map[string]interface{}{}
	for rows.Next() {
		var exam, subj string
		var subjId, total, easy, medium, hard int

		if err := rows.Scan(&exam, &subj, &subjId, &total, &easy, &medium, &hard); err != nil {
			continue
		}

		stats = append(stats, map[string]interface{}{
			"exam_type":  exam,
			"subject":    subj,
			"subject_id": subjId,
			"total":      total,
			"easy":       easy,
			"medium":     medium,
			"hard":       hard,
		})
	}

	utils.SuccessResponse(c, http.StatusOK, "Question statistics retrieved", stats)
}
