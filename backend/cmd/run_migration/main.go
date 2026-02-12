package main

import (
	"database/sql"
	"io/ioutil"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	// Load environment if available
	godotenv.Load("../.env")

	// Get database URL
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgresql://postgres:postgres@localhost:5432/examprep_ai?sslmode=disable"
	}

	log.Println("Connecting to database...")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}
	log.Println("✓ Connected successfully")

	// Read SQL file
	sqlFile := "h:/Project/Prject/AI/database/migrations/005_create_content_tables.up.sql"
	content, err := ioutil.ReadFile(sqlFile)
	if err != nil {
		log.Fatal("Failed to read SQL file:", err)
	}

	log.Println("Executing migration SQL...")
	_, err = db.Exec(string(content))
	if err != nil {
		log.Fatal("Failed to execute migration:", err)
	}

	log.Println("✅ Migration completed successfully!")
	log.Println("Tables created: questions, study_materials, videos, syllabus")
}
