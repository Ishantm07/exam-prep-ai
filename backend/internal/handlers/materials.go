package handlers

import (
	"bytes"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/examprep-ai/backend/internal/database"
	"github.com/examprep-ai/backend/internal/utils"
	"github.com/gin-gonic/gin"
)

type MaterialHandler struct{}

func NewMaterialHandler() *MaterialHandler {
	return &MaterialHandler{}
}

// StudyMaterial represents learning content from database
type StudyMaterial struct {
	ID            string   `json:"id"`
	ExamType      string   `json:"exam_type"`
	Subject       string   `json:"subject"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Content       string   `json:"content"`
	Difficulty    string   `json:"difficulty"`
	Topics        []string `json:"topics"`
	EstimatedTime string   `json:"estimated_time"`
	FileURL       *string  `json:"file_url"`
	Views         int      `json:"views"`
	CreatedAt     string   `json:"created_at"`
}

// ListMaterials returns study materials with filters
func (h *MaterialHandler) ListMaterials(c *gin.Context) {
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
	search := c.Query("search")

	// HARDCORE DEBUGGING: Write to specific file
	f, err := os.OpenFile("custom_debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		defer f.Close()
		logLine := fmt.Sprintf("[%s] Filter: Exam='%s', Subject='%s', Diff='%s'\n", time.Now().Format(time.RFC3339), examType, subject, difficulty)
		if _, err := f.WriteString(logLine); err != nil {
			fmt.Printf("Failed to write to log: %v\n", err)
		}
	}

	// Build query
	query := `
		SELECT m.id, ec.code as exam_type, s.name as subject, m.title, m.description, m.content, 
		       m.difficulty_level as difficulty, '[]'::jsonb as topics, m.estimated_time, m.view_count, m.created_at
		FROM study_materials m
		JOIN subjects s ON m.subject_id = s.id
		JOIN exam_categories ec ON s.exam_category_id = ec.id
		WHERE m.deleted_at IS NULL
	`
	args := []interface{}{}
	argNum := 1

	if examType != "" {
		// Match Code OR Name (case-insensitive)
		query += ` AND (LOWER(ec.code) = LOWER($` + strconv.Itoa(argNum) + `) OR LOWER(ec.name) = LOWER($` + strconv.Itoa(argNum) + `))`
		args = append(args, examType)
		argNum++
	}
	if subject != "" {
		// Use ILIKE with wildcards for flexible matching
		query += ` AND s.name ILIKE $` + strconv.Itoa(argNum)
		args = append(args, "%"+subject+"%")
		argNum++
	}
	if difficulty != "" && difficulty != "all" {
		query += ` AND LOWER(m.difficulty_level) = LOWER($` + strconv.Itoa(argNum) + `)`
		args = append(args, difficulty)
		argNum++
	}
	if search != "" {
		query += ` AND (m.title ILIKE $` + strconv.Itoa(argNum) + ` OR m.description ILIKE $` + strconv.Itoa(argNum) + `)`
		args = append(args, "%"+search+"%")
		argNum++
	}

	// Get total count
	countQuery := `SELECT COUNT(*) FROM (` + query + `) AS count_query`
	var total int
	sqlDB, _ := database.DB.DB()
	if err := sqlDB.QueryRow(countQuery, args...).Scan(&total); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to count materials")
		return
	}

	// Add pagination and sorting
	query += ` ORDER BY m.created_at DESC LIMIT $` + strconv.Itoa(argNum) + ` OFFSET $` + strconv.Itoa(argNum+1)
	args = append(args, limit, offset)

	// Execute query
	rows, err := sqlDB.Query(query, args...)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch materials: "+err.Error())
		return
	}
	defer rows.Close()

	materials := []StudyMaterial{}
	for rows.Next() {
		var m StudyMaterial
		var topicsJSON []byte

		err := rows.Scan(
			&m.ID, &m.ExamType, &m.Subject, &m.Title,
			&m.Description, &m.Content, &m.Difficulty,
			&topicsJSON, &m.EstimatedTime,
			&m.Views, &m.CreatedAt,
		)
		if err != nil {
			continue
		}

		// Parse JSON array
		// m.Topics will be empty as we pass empty array from query
		m.Topics = []string{}

		materials = append(materials, m)
	}

	totalPages := (total + limit - 1) / limit

	response := map[string]interface{}{
		"data": materials,
		"pagination": map[string]interface{}{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
		},
	}

	utils.SuccessResponse(c, http.StatusOK, "Materials retrieved successfully", response)
}

// GetMaterial returns a specific study material by ID
func (h *MaterialHandler) GetMaterial(c *gin.Context) {
	materialID := c.Param("id")

	query := `
		SELECT m.id, ec.code as exam_type, s.name as subject, m.title, m.description, m.content, 
		       m.difficulty_level as difficulty, '[]'::jsonb as topics, m.estimated_time, m.view_count, m.created_at
		FROM study_materials m
		JOIN subjects s ON m.subject_id = s.id
		JOIN exam_categories ec ON s.exam_category_id = ec.id
		WHERE m.id = $1 AND m.deleted_at IS NULL
	`

	var m StudyMaterial
	var topicsJSON []byte

	sqlDB, _ := database.DB.DB()
	err := sqlDB.QueryRow(query, materialID).Scan(
		&m.ID, &m.ExamType, &m.Subject, &m.Title,
		&m.Description, &m.Content, &m.Difficulty,
		&topicsJSON, &m.EstimatedTime,
		&m.Views, &m.CreatedAt,
	)

	if err == sql.ErrNoRows {
		utils.ErrorResponse(c, http.StatusNotFound, "Material not found")
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch material: "+err.Error())
		return
	}

	// Parse JSON array
	m.Topics = []string{} // Normalized compatibility

	// Increment view count
	sqlDB.Exec("UPDATE study_materials SET view_count = view_count + 1 WHERE id = $1", materialID)

	utils.SuccessResponse(c, http.StatusOK, "Material retrieved successfully", m)
}

// GetMaterialStats returns statistics about materials
func (h *MaterialHandler) GetMaterialStats(c *gin.Context) {
	examType := c.Query("exam_type")

	query := `
		SELECT 
			ec.code as exam_type,
			s.name as subject,
            s.id as subject_id,
			COUNT(*) as total,
			SUM(CASE WHEN m.difficulty_level = 'beginner' THEN 1 ELSE 0 END) as beginner,
			SUM(CASE WHEN m.difficulty_level = 'intermediate' THEN 1 ELSE 0 END) as intermediate,
			SUM(CASE WHEN m.difficulty_level = 'advanced' THEN 1 ELSE 0 END) as advanced
		FROM study_materials m
		JOIN subjects s ON m.subject_id = s.id
		JOIN exam_categories ec ON s.exam_category_id = ec.id
		WHERE m.deleted_at IS NULL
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
		var subjId, total, beginner, intermediate, advanced int

		if err := rows.Scan(&exam, &subj, &subjId, &total, &beginner, &intermediate, &advanced); err != nil {
			continue
		}

		stats = append(stats, map[string]interface{}{
			"exam_type":    exam,
			"subject":      subj,
			"subject_id":   subjId,
			"total":        total,
			"beginner":     beginner,
			"intermediate": intermediate,
			"advanced":     advanced,
		})
	}

	utils.SuccessResponse(c, http.StatusOK, "Material statistics retrieved", stats)
}

// Helper function to get material by ID
func (h *MaterialHandler) getMaterialByID(materialID string) (*StudyMaterial, error) {
	query := `
		SELECT m.id, ec.code as exam_type, s.name as subject, m.title, m.description, m.content, 
		       m.difficulty_level as difficulty, '[]'::jsonb as topics, m.estimated_time, m.view_count, m.created_at
		FROM study_materials m
		JOIN subjects s ON m.subject_id = s.id
		JOIN exam_categories ec ON s.exam_category_id = ec.id
		WHERE m.id = $1 AND m.deleted_at IS NULL
	`

	var m StudyMaterial
	var topicsJSON []byte

	sqlDB, _ := database.DB.DB()
	err := sqlDB.QueryRow(query, materialID).Scan(
		&m.ID, &m.ExamType, &m.Subject, &m.Title,
		&m.Description, &m.Content, &m.Difficulty,
		&topicsJSON, &m.EstimatedTime,
		&m.Views, &m.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	m.Topics = []string{}
	return &m, nil
}

// ExportMaterialPDF exports a study material as PDF
func (h *MaterialHandler) ExportMaterialPDF(c *gin.Context) {
	materialID := c.Param("id")

	// Fetch material
	material, err := h.getMaterialByID(materialID)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.ErrorResponse(c, http.StatusNotFound, "Material not found")
		} else {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch material")
		}
		return
	}

	// Generate HTML content
	htmlContent := h.generateHTMLContent(material)

	// Set headers for PDF download
	filename := strings.ReplaceAll(material.Title, " ", "_") + ".pdf"
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))

	// For now, serve as HTML (in production, use a PDF library like wkhtmltopdf or go-pdf)
	// This is a simplified version - you would integrate a proper PDF generator
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(htmlContent))
}

// ExportMaterialDOCX exports a study material as DOCX
func (h *MaterialHandler) ExportMaterialDOCX(c *gin.Context) {
	materialID := c.Param("id")

	// Fetch material
	material, err := h.getMaterialByID(materialID)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.ErrorResponse(c, http.StatusNotFound, "Material not found")
		} else {
			utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch material")
		}
		return
	}

	// Generate DOCX content (simplified - in production use a proper library)
	docxContent := h.generateDOCXContent(material)

	// Set headers for DOCX download
	filename := strings.ReplaceAll(material.Title, " ", "_") + ".docx"
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))

	c.Data(http.StatusOK, "application/octet-stream", docxContent)
}

// Generate HTML content for PDF export
func (h *MaterialHandler) generateHTMLContent(material *StudyMaterial) string {
	// Convert markdown to HTML
	htmlContent := markdownToHTML(material.Content)

	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>%s</title>
    <style>
        body {
            font-family: 'Arial', 'Helvetica', sans-serif;
            line-height: 1.6;
            max-width: 800px;
            margin: 40px auto;
            padding: 20px;
            color: #333;
        }
        h1 {
            color: #2c3e50;
            border-bottom: 3px solid #3498db;
            padding-bottom: 10px;
        }
        h2 {
            color: #34495e;
            margin-top: 30px;
            border-bottom: 2px solid #ecf0f1;
            padding-bottom: 5px;
        }
        h3 {
            color: #7f8c8d;
            margin-top: 20px;
        }
        .metadata {
            background: #ecf0f1;
            padding: 15px;
            border-radius: 5px;
            margin-bottom: 30px;
        }
        .metadata p {
            margin: 5px 0;
        }
        strong {
            color: #2c3e50;
        }
        ul, ol {
            margin: 15px 0;
            padding-left: 30px;
        }
        li {
            margin: 8px 0;
        }
        table {
            width: 100%%;
            border-collapse: collapse;
            margin: 20px 0;
        }
        th, td {
            border: 1px solid #ddd;
            padding: 12px;
            text-align: left;
        }
        th {
            background-color: #3498db;
            color: white;
        }
        @media print {
            body {
                margin: 0;
                padding: 20px;
            }
        }
    </style>
</head>
<body>
    <h1>%s</h1>
    <div class="metadata">
        <p><strong>Subject:</strong> %s</p>
        <p><strong>Difficulty:</strong> %s</p>
        <p><strong>Estimated Time:</strong> %s</p>
        <p><strong>Description:</strong> %s</p>
    </div>
    <div class="content">
        %s
    </div>
    <hr style="margin-top: 40px; border: none; border-top: 1px solid #ddd;">
    <p style="text-align: center; color: #7f8c8d; font-size: 0.9em;">
        ExamPrep AI - Your Path to Success
    </p>
</body>
</html>
`, material.Title, material.Title, material.Subject, strings.ToUpper(material.Difficulty),
		material.EstimatedTime, material.Description, htmlContent)

	return html
}

// Generate DOCX content (simplified version)
func (h *MaterialHandler) generateDOCXContent(material *StudyMaterial) []byte {
	// This is a simplified version that creates a basic text file
	// In production, use a proper DOCX library like github.com/nguyenthenguyen/docx

	var buf bytes.Buffer
	buf.WriteString(fmt.Sprintf("%s\n\n", material.Title))
	buf.WriteString(fmt.Sprintf("Subject: %s\n", material.Subject))
	buf.WriteString(fmt.Sprintf("Difficulty: %s\n", strings.ToUpper(material.Difficulty)))
	buf.WriteString(fmt.Sprintf("Estimated Time: %s\n", material.EstimatedTime))
	buf.WriteString(fmt.Sprintf("Description: %s\n\n", material.Description))
	buf.WriteString("---\n\n")
	buf.WriteString(material.Content)
	buf.WriteString("\n\n---\nExamPrep AI - Your Path to Success")

	return buf.Bytes()
}

// Convert markdown to HTML
func markdownToHTML(markdown string) string {
	html := markdown

	// Headers
	html = strings.ReplaceAll(html, "\r\n", "\n")
	lines := strings.Split(html, "\n")
	var result []string

	for _, line := range lines {
		// H1
		if strings.HasPrefix(line, "# ") {
			line = "<h1>" + strings.TrimPrefix(line, "# ") + "</h1>"
		} else if strings.HasPrefix(line, "## ") {
			// H2
			line = "<h2>" + strings.TrimPrefix(line, "## ") + "</h2>"
		} else if strings.HasPrefix(line, "### ") {
			// H3
			line = "<h3>" + strings.TrimPrefix(line, "### ") + "</h3>"
		} else if strings.HasPrefix(line, "#### ") {
			// H4
			line = "<h4>" + strings.TrimPrefix(line, "#### ") + "</h4>"
		} else if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			// List items
			line = "<li>" + strings.TrimPrefix(strings.TrimPrefix(line, "- "), "* ") + "</li>"
		} else if strings.TrimSpace(line) == "" {
			// Empty lines become paragraph breaks
			line = "<br>"
		} else if !strings.HasPrefix(line, "<") {
			// Regular text becomes paragraph
			line = "<p>" + line + "</p>"
		}

		result = append(result, line)
	}

	html = strings.Join(result, "\n")

	// Bold
	html = strings.ReplaceAll(html, "**", "<strong>")
	html = strings.ReplaceAll(html, "</strong>", "</strong>")

	// Checkmarks
	html = strings.ReplaceAll(html, "✓", "<span style='color: #27ae60;'>✓</span>")

	return html
}
