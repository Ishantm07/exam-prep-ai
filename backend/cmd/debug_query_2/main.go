package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"), os.Getenv("DB_PORT"),
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Test params replicating the failure case
	examType := "upsc" // Try "UPSC Civil Services" next
	subject := "Economics"
	difficulty := "intermediate"

	runTest(db, examType, subject, difficulty)
	runTest(db, "UPSC Civil Services", subject, difficulty)
}

func runTest(db *sql.DB, examType, subject, difficulty string) {
	fmt.Printf("\n--- Testing with Exam='%s', Subject='%s', Diff='%s' ---\n", examType, subject, difficulty)

	query := `
		SELECT m.id, ec.code, ec.name, s.name, m.difficulty_level
		FROM study_materials m
		JOIN subjects s ON m.subject_id = s.id
		JOIN exam_categories ec ON s.exam_category_id = ec.id
		WHERE m.deleted_at IS NULL
	`
	args := []interface{}{}
	argNum := 1

	if examType != "" {
		// Exact replication of ListMaterials
		query += ` AND (LOWER(ec.code) = LOWER($` + strconv.Itoa(argNum) + `) OR LOWER(ec.name) = LOWER($` + strconv.Itoa(argNum) + `))`
		args = append(args, examType)
		argNum++
	}
	if subject != "" {
		query += ` AND s.name ILIKE $` + strconv.Itoa(argNum)
		args = append(args, "%"+subject+"%")
		argNum++
	}
	if difficulty != "" && difficulty != "all" {
		query += ` AND LOWER(m.difficulty_level) = LOWER($` + strconv.Itoa(argNum) + `)`
		args = append(args, difficulty)
		argNum++
	}

	fmt.Println("Query:", query)
	fmt.Println("Args:", args)

	rows, err := db.Query(query, args...)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var id, code, ename, sname, diff string
		rows.Scan(&id, &code, &ename, &sname, &diff)
		fmt.Printf("Found: %s | %s | %s | %s | %s\n", id, code, ename, sname, diff)
		count++
	}
	fmt.Printf("Total: %d\n", count)
}
