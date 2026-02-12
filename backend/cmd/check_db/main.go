package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func main() {
	dbURL := "postgresql://postgres:postgres@localhost:5432/examprep_ai?sslmode=disable"

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}
	defer db.Close()

	// Check questions
	var qCount int
	db.QueryRow("SELECT COUNT(*) FROM questions").Scan(&qCount)
	fmt.Printf("Questions in DB: %d\n", qCount)

	// Check materials
	var mCount int
	db.QueryRow("SELECT COUNT(*) FROM study_materials").Scan(&mCount)
	fmt.Printf("Study Materials in DB: %d\n", mCount)

	// Check videos
	var vCount int
	db.QueryRow("SELECT COUNT(*) FROM videos").Scan(&vCount)
	fmt.Printf("Videos in DB: %d\n", vCount)

	// List materials
	rows, _ := db.Query("SELECT exam_type, subject, title FROM study_materials LIMIT 5")
	defer rows.Close()

	fmt.Println("\nStudy Materials:")
	for rows.Next() {
		var examType, subject, title string
		rows.Scan(&examType, &subject, &title)
		fmt.Printf("  - %s | %s | %s\n", examType, subject, title)
	}
}
