package handlers

import (
	"net/http"
	"time"

	"github.com/examprep-ai/backend/internal/config"
	"github.com/examprep-ai/backend/internal/database"
	"github.com/examprep-ai/backend/internal/middleware"
	"github.com/examprep-ai/backend/internal/models"
	"github.com/examprep-ai/backend/internal/utils"
	"github.com/gin-gonic/gin"
)

type SubscriptionHandler struct {
	cfg *config.Config
}

func NewSubscriptionHandler(cfg *config.Config) *SubscriptionHandler {
	return &SubscriptionHandler{cfg: cfg}
}

type UpgradeRequest struct {
	CardNumber string `json:"card_number" binding:"required"`
	ExpiryDate string `json:"expiry_date" binding:"required"`
	CVV        string `json:"cvv" binding:"required"`
	Plan       string `json:"plan" binding:"required"` // "monthly" or "yearly"
}

// Upgrade handles user subscription upgrades
func (h *SubscriptionHandler) Upgrade(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var req UpgradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Mock Payment Processing
	// In a real app, we would call Stripe/Razorpay here
	if req.CardNumber == "0000000000000000" { // Simulate failure
		utils.ErrorResponse(c, http.StatusPaymentRequired, "Payment failed: Invalid card")
		return
	}

	// Retrieve user
	var user models.User
	if err := database.DB.First(&user, "id = ?", userID).Error; err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User not found")
		return
	}

	// Update user status
	user.IsPremium = true
	if err := database.DB.Save(&user).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update user status")
		return
	}

	// Generate new access token with premium status
	accessToken, err := utils.GenerateToken(user.ID, user.Email, user.IsPremium, &h.cfg.JWT)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate new token")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Subscription upgraded successfully", map[string]interface{}{
		"is_premium":   true,
		"access_token": accessToken,
		"plan":         req.Plan,
		"expires_at":   time.Now().AddDate(1, 0, 0), // Mock 1 year
	})
}
