package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/examprep-ai/backend/internal/config"
)

// AIService handles AI interactions
type AIService struct {
	cfg *config.Config
}

// NewAIService creates a new AI service
func NewAIService(cfg *config.Config) *AIService {
	return &AIService{
		cfg: cfg,
	}
}

// ChatRequest represents the chat payload
type ChatRequest struct {
	Message string `json:"message"`
	History []struct {
		Role    string `json:"role"` // "user" or "model"
		Content string `json:"content"`
	} `json:"history"`
	Context struct {
		Type     string `json:"type"`     // e.g., "technical", "personal"
		Duration int    `json:"duration"` // in minutes
	} `json:"context"`
}

// ChatResponse represents the AI response
type ChatResponse struct {
	Message  string `json:"message"`
	Feedback string `json:"feedback,omitempty"`
}

// GenerateInterviewResponse calls Gemini API
func (s *AIService) GenerateInterviewResponse(req ChatRequest) (*ChatResponse, error) {
	apiKey := s.cfg.AI.GeminiAPIKey
	if apiKey == "" {
		return nil, fmt.Errorf("Gemini API key not configured")
	}

	url := "https://generativelanguage.googleapis.com/v1beta/models/gemini-flash-latest:generateContent?key=" + apiKey

	// Construct prompt
	systemPrompt := fmt.Sprintf("You are an expert interviewer conducting a %s interview. "+
		"Your goal is to assess the candidate's suitability. "+
		"Be professional, encouraging, but rigorous. "+
		"Ask one question at a time. "+
		"Keep responses concise (under 200 words). "+
		"If the candidate's answer is good, acknowledge it and move to the next topic. "+
		"If the answer is weak, ask a follow-up or provide a brief correction before moving on.", req.Context.Type)

	// System instruction (Gemini supports system instructions, but for simplicity via REST, we can prepend to history or use 'system' role if supported,
	// or just prepend to the first user message. Gemini 1.5 Flash supports system instructions, but simpler to just add context in 0th turn or system_instruction field)

	// Using the system_instruction field for 1.5 Flash
	requestBody := map[string]interface{}{
		"system_instruction": map[string]interface{}{
			"parts": []map[string]interface{}{
				{"text": systemPrompt},
			},
		},
		"contents": []map[string]interface{}{},
		"generationConfig": map[string]interface{}{
			"temperature":     0.7,
			"maxOutputTokens": 300,
		},
	}

	// Add history
	historyContents := []map[string]interface{}{}
	for _, msg := range req.History {
		role := "user"
		if msg.Role == "ai" || msg.Role == "model" {
			role = "model"
		}
		historyContents = append(historyContents, map[string]interface{}{
			"role": role,
			"parts": []map[string]interface{}{
				{"text": msg.Content},
			},
		})
	}

	// Add current message
	historyContents = append(historyContents, map[string]interface{}{
		"role": "user",
		"parts": []map[string]interface{}{
			{"text": req.Message},
		},
	})

	requestBody["contents"] = historyContents

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	// Make HTTP request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Gemini API error: %s", string(bodyBytes))
	}

	// Parse response
	var geminiResp struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&geminiResp); err != nil {
		return nil, err
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("empty response from AI")
	}

	aiMessage := geminiResp.Candidates[0].Content.Parts[0].Text

	return &ChatResponse{
		Message: aiMessage,
	}, nil
}
