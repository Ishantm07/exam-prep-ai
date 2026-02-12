package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	// Load .env file
	if err := godotenv.Load(".env"); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	// Connect to database
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Test parameters
	examType := "ssc"
	subject := "English Comprehension"
	difficulty := "beginner"

	fmt.Printf("Testing with: Exam=%s, Subject='%s', Difficulty=%s\n", examType, subject, difficulty)

	// Build query similar to handler
	query := `
		SELECT m.id, m.title, s.name as subject
		FROM study_materials m
		JOIN subjects s ON m.subject_id = s.id
		JOIN exam_categories ec ON s.exam_category_id = ec.id
		WHERE m.deleted_at IS NULL
	`
	args := []interface{}{}
	argNum := 1

	if examType != "" {
		query += fmt.Sprintf(" AND ec.code = $%d", argNum)
		args = append(args, examType)
		argNum++
	}
	if subject != "" {
		query += fmt.Sprintf(" AND s.name ILIKE $%d", argNum)
		args = append(args, subject)
		argNum++
	}
	if difficulty != "" {
		query += fmt.Sprintf(" AND m.difficulty_level = $%d", argNum)
		args = append(args, difficulty)
		argNum++
	}

	fmt.Println("Query:", query)
	fmt.Println("Args:", args)

	rows, err := db.Query(query, args...)
	if err != nil {
		log.Fatal("Query error:", err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var id, title, subj string
		if err := rows.Scan(&id, &title, &subj); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Found: %s - %s (%s)\n", id, title, subj)
		count++
	}
	fmt.Printf("Total found: %d\n", count)
}
