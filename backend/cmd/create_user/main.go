package main

import (
	"log"

	"github.com/examprep-ai/backend/internal/config"
	"github.com/examprep-ai/backend/internal/database"
	"github.com/examprep-ai/backend/internal/models"
	"github.com/examprep-ai/backend/internal/utils"
)

func main() {
	// 1. Load Configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// 2. Connect to Database
	if err := database.Connect(&cfg.Database); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close()

	// 3. Define Dummy User Credentials
	email := "dummy@examprep.ai"
	password := "dummy123"
	fullName := "Dummy Tester"

	// 4. Check if user already exists
	var count int64
	database.DB.Model(&models.User{}).Where("email = ?", email).Count(&count)
	if count > 0 {
		log.Printf("User '%s' allready exists. Skipping creation.", email)
		return
	}

	// 5. Hash the password
	hashedPassword, err := utils.HashPassword(password, 10)
	if err != nil {
		log.Fatal("Failed to hash password:", err)
	}

	// 6. Create the User object
	user := models.User{
		Email:         email,
		PasswordHash:  hashedPassword,
		FullName:      fullName,
		TargetExam:    "UPSC CSE",
		IsActive:      true,
		EmailVerified: true,
		IsPremium:     true, // Granting premium for full testing access
	}

	// 7. Insert into Database
	if err := database.DB.Create(&user).Error; err != nil {
		log.Fatal("Failed to create user record:", err)
	}

	log.Println("========================================")
	log.Println("✅ Dummy User Created Successfully!")
	log.Printf("📧 Email:    %s\n", email)
	log.Printf("🔑 Password: %s\n", password)
	log.Println("========================================")
}
