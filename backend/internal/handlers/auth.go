package handlers

import (
	"net/http"
	"time"

	"github.com/examprep-ai/backend/internal/config"
	"github.com/examprep-ai/backend/internal/database"
	"github.com/examprep-ai/backend/internal/models"
	"github.com/examprep-ai/backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	cfg *config.Config
}

func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{cfg: cfg}
}

// SignupRequest represents the signup request body
type SignupRequest struct {
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=8"`
	FullName   string `json:"full_name" binding:"required"`
	TargetExam string `json:"target_exam"`
}

// LoginRequest represents the login request body
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse represents the authentication response
type AuthResponse struct {
	User         UserResponse `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresIn    int64        `json:"expires_in"`
}

// UpdateProfileRequest represents profile update data
type UpdateProfileRequest struct {
	FullName          string `json:"full_name"`
	TargetExam        string `json:"target_exam"`
	EducationLevel    string `json:"education_level"`
	DateOfBirth       string `json:"date_of_birth"` // YYYY-MM-DD
	ProfilePictureURL string `json:"profile_picture_url"`
}

// UserResponse represents user data in responses
type UserResponse struct {
	ID                uuid.UUID  `json:"id"`
	Email             string     `json:"email"`
	FullName          string     `json:"full_name"`
	TargetExam        string     `json:"target_exam,omitempty"`
	EducationLevel    string     `json:"education_level,omitempty"`
	DateOfBirth       string     `json:"date_of_birth,omitempty"`
	ProfilePictureURL string     `json:"profile_picture_url,omitempty"`
	EmailVerified     bool       `json:"email_verified"`
	IsPremium         bool       `json:"is_premium"`
	CreatedAt         time.Time  `json:"created_at"`
	LastLoginAt       *time.Time `json:"last_login_at,omitempty"`
}

// Signup handles user registration
func (h *AuthHandler) Signup(c *gin.Context) {
	var req SignupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Check if user already exists
	var existingUser models.User
	if err := database.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		utils.ErrorResponse(c, http.StatusConflict, "User with this email already exists")
		return
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password, h.cfg.Security.BcryptCost)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	// Create user
	user := models.User{
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FullName:     req.FullName,
		TargetExam:   req.TargetExam,
		IsActive:     true,
	}

	if err := database.DB.Create(&user).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create user")
		return
	}

	// Generate tokens
	accessToken, err := utils.GenerateToken(user.ID, user.Email, user.IsPremium, &h.cfg.JWT)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate access token")
		return
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID, user.Email, &h.cfg.JWT)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate refresh token")
		return
	}

	// Save session
	session := models.UserSession{
		UserID:       user.ID,
		RefreshToken: refreshToken,
		IPAddress:    c.ClientIP(),
		ExpiresAt:    time.Now().Add(h.cfg.JWT.RefreshExpiry),
	}
	database.DB.Create(&session)

	// Prepare response
	response := AuthResponse{
		User: UserResponse{
			ID:            user.ID,
			Email:         user.Email,
			FullName:      user.FullName,
			TargetExam:    user.TargetExam,
			EmailVerified: user.EmailVerified,
			IsPremium:     user.IsPremium,
			CreatedAt:     user.CreatedAt,
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(h.cfg.JWT.Expiry.Seconds()),
	}

	utils.SuccessResponse(c, http.StatusCreated, "User registered successfully", response)
}

// Login handles user authentication
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	// Find user
	var user models.User
	if err := database.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	// Check if user is active
	if !user.IsActive {
		utils.ErrorResponse(c, http.StatusForbidden, "Account is inactive")
		return
	}

	// Verify password
	if !utils.CheckPassword(user.PasswordHash, req.Password) {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	// Update last login
	now := time.Now()
	user.LastLoginAt = &now
	database.DB.Save(&user)

	// Generate tokens
	accessToken, err := utils.GenerateToken(user.ID, user.Email, user.IsPremium, &h.cfg.JWT)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate access token")
		return
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID, user.Email, &h.cfg.JWT)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to generate refresh token")
		return
	}

	// Save session
	session := models.UserSession{
		UserID:       user.ID,
		RefreshToken: refreshToken,
		IPAddress:    c.ClientIP(),
		ExpiresAt:    time.Now().Add(h.cfg.JWT.RefreshExpiry),
	}
	database.DB.Create(&session)

	dob := ""
	if user.DateOfBirth != nil {
		dob = user.DateOfBirth.Format("2006-01-02")
	}

	// Prepare response
	response := AuthResponse{
		User: UserResponse{
			ID:                user.ID,
			Email:             user.Email,
			FullName:          user.FullName,
			TargetExam:        user.TargetExam,
			EducationLevel:    user.EducationLevel,
			DateOfBirth:       dob,
			ProfilePictureURL: user.ProfilePictureURL,
			EmailVerified:     user.EmailVerified,
			IsPremium:         user.IsPremium,
			CreatedAt:         user.CreatedAt,
			LastLoginAt:       user.LastLoginAt,
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(h.cfg.JWT.Expiry.Seconds()),
	}

	utils.SuccessResponse(c, http.StatusOK, "Login successful", response)
}

// GetProfile returns the current user's profile
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var user models.User
	if err := database.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User not found")
		return
	}

	dob := ""
	if user.DateOfBirth != nil {
		dob = user.DateOfBirth.Format("2006-01-02")
	}

	response := UserResponse{
		ID:                user.ID,
		Email:             user.Email,
		FullName:          user.FullName,
		TargetExam:        user.TargetExam,
		EducationLevel:    user.EducationLevel,
		DateOfBirth:       dob,
		ProfilePictureURL: user.ProfilePictureURL,
		EmailVerified:     user.EmailVerified,
		IsPremium:         user.IsPremium,
		CreatedAt:         user.CreatedAt,
		LastLoginAt:       user.LastLoginAt,
	}

	utils.SuccessResponse(c, http.StatusOK, "Profile retrieved successfully", response)
}

// UpdateProfile updates the current user's profile
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	var user models.User
	if err := database.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User not found")
		return
	}

	// Update fields
	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.TargetExam != "" {
		user.TargetExam = req.TargetExam
	}
	if req.EducationLevel != "" {
		user.EducationLevel = req.EducationLevel
	}
	if req.ProfilePictureURL != "" {
		user.ProfilePictureURL = req.ProfilePictureURL
	}
	if req.DateOfBirth != "" {
		dob, err := time.Parse("2006-01-02", req.DateOfBirth)
		if err == nil {
			user.DateOfBirth = &dob
		}
	}

	if err := database.DB.Save(&user).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update profile")
		return
	}

	dobStr := ""
	if user.DateOfBirth != nil {
		dobStr = user.DateOfBirth.Format("2006-01-02")
	}

	response := UserResponse{
		ID:                user.ID,
		Email:             user.Email,
		FullName:          user.FullName,
		TargetExam:        user.TargetExam,
		EducationLevel:    user.EducationLevel,
		DateOfBirth:       dobStr,
		ProfilePictureURL: user.ProfilePictureURL,
		EmailVerified:     user.EmailVerified,
		IsPremium:         user.IsPremium,
		CreatedAt:         user.CreatedAt,
		LastLoginAt:       user.LastLoginAt,
	}

	utils.SuccessResponse(c, http.StatusOK, "Profile updated successfully", response)
}

// Logout invalidates the user's session
func (h *AuthHandler) Logout(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Delete all sessions for this user
	database.DB.Where("user_id = ?", userID).Delete(&models.UserSession{})

	utils.SuccessResponse(c, http.StatusOK, "Logout successful", nil)
}
