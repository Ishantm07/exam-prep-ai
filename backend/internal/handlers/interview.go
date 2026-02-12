package handlers

import (
	"net/http"

	"github.com/examprep-ai/backend/internal/services"
	"github.com/examprep-ai/backend/internal/utils"
	"github.com/gin-gonic/gin"
)

// InterviewHandler handles interview related requests
type InterviewHandler struct {
	aiService *services.AIService
}

// NewInterviewHandler creates a new interview handler
func NewInterviewHandler(aiService *services.AIService) *InterviewHandler {
	return &InterviewHandler{
		aiService: aiService,
	}
}

// Chat handles the interview chat interaction
func (h *InterviewHandler) Chat(c *gin.Context) {
	var req services.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Validate request
	if req.Message == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Message is required")
		return
	}

	response, err := h.aiService.GenerateInterviewResponse(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "AI Service Error: "+err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Response generated", response)
}
