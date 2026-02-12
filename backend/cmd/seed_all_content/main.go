package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// Common subjects for each exam type
var examSubjects = map[string][]string{
	"upsc":    {"history", "geography", "polity", "economy", "science", "environment"},
	"ssc":     {"reasoning", "quantitative_aptitude", "english", "general_awareness"},
	"banking": {"reasoning", "quantitative_aptitude", "english", "banking_awareness", "computer"},
	"railway": {"reasoning", "mathematics", "general_science", "general_awareness"},
	"state":   {"history", "geography", "polity", "current_affairs", "general_knowledge"},
	"defense": {"reasoning", "mathematics", "english", "general_knowledge", "physics"},
}

func main() {
	godotenv.Load("../.env")
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgresql://postgres:postgres@localhost:5432/examprep_ai?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}
	defer db.Close()

	log.Println("✓ Connected to database")

	// Start transaction
	tx, err := db.Begin()
	if err != nil {
		log.Fatal("Failed to begin transaction:", err)
	}

	// Clear existing content
	log.Println("Clearing existing content...")
	tx.Exec("TRUNCATE questions, study_materials, videos CASCADE")

	// Seed all content
	if err := seedQuestions(tx); err != nil {
		tx.Rollback()
		log.Fatal("Failed to seed questions:", err)
	}

	if err := seedMaterials(tx); err != nil {
		tx.Rollback()
		log.Fatal("Failed to seed materials:", err)
	}

	if err := seedVideos(tx); err != nil {
		tx.Rollback()
		log.Fatal("Failed to seed videos:", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		log.Fatal("Failed to commit:", err)
	}

	log.Println("✅ All content seeded successfully!")

	// Print summary
	printSummary(db)
}

func seedQuestions(tx *sql.Tx) error {
	log.Println("Seeding questions...")

	questionTemplates := []map[string]interface{}{
		{
			"question":    "What is %s in the context of %s?",
			"options":     []string{"Option A about %s", "Option B about %s", "Option C about %s", "Option D about %s"},
			"correct":     0,
			"explanation": "This question tests understanding of fundamental concepts in %s.",
			"difficulty":  "easy",
		},
		{
			"question":    "Which of the following statements about %s is correct?",
			"options":     []string{"Statement 1", "Statement 2", "Statement 3", "Statement 4"},
			"correct":     1,
			"explanation": "Understanding %s requires knowledge of key principles.",
			"difficulty":  "medium",
		},
		{
			"question":    "Analyze the impact of %s on %s.",
			"options":     []string{"Significant positive impact", "Moderate impact", "Negative impact", "No impact"},
			"correct":     0,
			"explanation": "Advanced analysis of %s concepts.",
			"difficulty":  "hard",
		},
	}

	count := 0
	for examType, subjects := range examSubjects {
		for _, subject := range subjects {
			// Add 10 questions per subject
			for i := 0; i < 10; i++ {
				template := questionTemplates[i%len(questionTemplates)]

				optionsJSON, _ := json.Marshal(template["options"])
				topicsJSON, _ := json.Marshal([]string{"Topic 1", "Topic 2"})

				question := fmt.Sprintf(template["question"].(string), subject, examType)
				explanation := fmt.Sprintf(template["explanation"].(string), subject)

				_, err := tx.Exec(`
					INSERT INTO questions (exam_type, subject, question, options, correct_index, explanation, difficulty, topics)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
				`, examType, subject, question, optionsJSON, template["correct"], explanation, template["difficulty"], topicsJSON)

				if err != nil {
					return err
				}
				count++
			}
		}
	}

	log.Printf("✓ Seeded %d questions\n", count)
	return nil
}

func seedMaterials(tx *sql.Tx) error {
	log.Println("Seeding study materials...")

	materialTemplate := `# %s - Complete Guide

## Introduction
This comprehensive guide covers all essential topics in %s for %s examination preparation.

## Key Topics

### Topic 1: Fundamentals
Understanding the basic concepts and principles of %s is crucial for exam success.

**Important Points:**
- Concept A
- Concept B  
- Concept C

### Topic 2: Advanced Concepts
Deep dive into advanced topics that frequently appear in exams.

**Key Areas:**
- Advanced theory
- Practical applications
- Problem-solving techniques

### Topic 3: Exam Strategy
How to approach %s questions effectively in the examination.

## Practice Questions
Regular practice with sample questions helps reinforce learning.

## Conclusion
Mastering %s requires consistent study and practice. Focus on understanding core concepts rather than rote memorization.`

	count := 0
	for examType, subjects := range examSubjects {
		for _, subject := range subjects {
			// Add 3 materials per subject
			for i, difficulty := range []string{"beginner", "intermediate", "advanced"} {
				title := fmt.Sprintf("%s - %s (%s Level)", subject, examType, difficulty)
				description := fmt.Sprintf("Comprehensive %s level study material for %s in %s exam", difficulty, subject, examType)
				content := fmt.Sprintf(materialTemplate, subject, subject, examType, subject, subject, subject)

				topicsJSON, _ := json.Marshal([]string{"Fundamentals", "Advanced Topics", "Practice"})

				_, err := tx.Exec(`
					INSERT INTO study_materials (exam_type, subject, title, description, content, difficulty, topics, estimated_time, views)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
				`, examType, subject, title, description, content, difficulty, topicsJSON, fmt.Sprintf("%d min", (i+1)*30), i*10)

				if err != nil {
					return err
				}
				count++
			}
		}
	}

	log.Printf("✓ Seeded %d study materials\n", count)
	return nil
}

func seedVideos(tx *sql.Tx) error {
	log.Println("Seeding videos...")

	youtubeIDs := []string{"dQw4w9WgXcQ", "9bZkp7q19f0", "kJQP7kiw5Fk", "L_jWHffIx5E"}
	channels := []string{"Education Hub", "Exam Success", "Study Expert", "Learn Today"}

	count := 0
	for examType, subjects := range examSubjects {
		for _, subject := range subjects {
			// Add 2 videos per subject
			for i := 0; i < 2; i++ {
				title := fmt.Sprintf("%s Complete Tutorial - %s Exam", subject, examType)
				description := fmt.Sprintf("Master %s concepts for %s with this comprehensive video tutorial", subject, examType)
				difficulty := []string{"beginner", "intermediate"}[i]

				_, err := tx.Exec(`
					INSERT INTO videos (exam_type, subject, title, description, youtube_id, difficulty, duration, channel_name, views, likes)
					VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
				`, examType, subject, title, description, youtubeIDs[i%len(youtubeIDs)], difficulty,
					fmt.Sprintf("%d:00", 15+i*10), channels[i%len(channels)], (i+1)*100, (i+1)*20)

				if err != nil {
					return err
				}
				count++
			}
		}
	}

	log.Printf("✓ Seeded %d videos\n", count)
	return nil
}

func printSummary(db *sql.DB) {
	log.Println("\n📊 Content Summary by Exam:")

	for examType := range examSubjects {
		var qCount, mCount, vCount int
		db.QueryRow("SELECT COUNT(*) FROM questions WHERE exam_type = $1", examType).Scan(&qCount)
		db.QueryRow("SELECT COUNT(*) FROM study_materials WHERE exam_type = $1", examType).Scan(&mCount)
		db.QueryRow("SELECT COUNT(*) FROM videos WHERE exam_type = $1", examType).Scan(&vCount)

		log.Printf("%s: %d questions, %d materials, %d videos", examType, qCount, mCount, vCount)
	}
}
