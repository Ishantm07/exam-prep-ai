package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func main() {
	// Database connection string (adjust as needed)
	connStr := "host=localhost port=5432 user=postgres password=postgres dbname=examprep_ai sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Clear existing videos
	_, err = db.Exec("DELETE FROM videos")
	if err != nil {
		log.Printf("Error clearing videos: %v", err)
	}
	fmt.Println("Cleared existing videos")

	// Get subjects
	rows, err := db.Query("SELECT id, name, exam_category_id FROM subjects")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	subjectMap := make(map[string]int)
	fmt.Println("Available subjects:")
	for rows.Next() {
		var id int
		var name string
		var catID int
		if err := rows.Scan(&id, &name, &catID); err != nil {
			log.Fatal(err)
		}
		subjectMap[name] = id
		fmt.Printf(" - %s (ID: %d)\n", name, id)
	}

	videos := []struct {
		Subject    string
		Title      string
		Desc       string
		YoutubeID  string
		Difficulty string
		Duration   string
		IsPremium  bool
	}{
		// UPSC
		{"History", "Indus Valley Civilization - Crash Course", "Comprehensive overview of the Harappan Civilization", "MOQ-YQ7E8", "beginner", "11:32", false},
		{"Polity & Governance", "Introduction to Laxmikanth - Indian Polity", "Essential guide for UPSC CSE/IAS aspirants", "A_s4TzJ6r04", "intermediate", "45:00", false},
		{"Geography", "India's Location & Extreme Points (NCERT)", "Lecture 1 on Indian Geography based on NCERT", "QG98XFx2MJg", "beginner", "35:20", false},
		{"Economics", "Mrunal Economy: Preparation Strategy", "Lecture 1: Overview of Economy for competitive exams", "KUGXdvm7Wa8", "advanced", "52:15", false},

		// SSC
		{"Quantitative Aptitude", "SSC GD Maths - Shortcut Methods", "Most important questions and tricks for exams", "Wdqs8XNJcmc", "intermediate", "25:40", false},
		{"Reasoning Ability", "Blood Relation Tricks (Part 1)", "Solve reasoning problems quickly - wifistudy", "Jm_2o5_Xb0k", "beginner", "18:55", false},

		// Banking
		{"Banking Awareness", "Complete Banking Knowledge in One Shot", "Comprehensive coverage for Banking & Insurance Exams", "s_kPjP6fF2w", "advanced", "1:45:00", false},

		// Defense
		{"Mathematics", "NDA Trigonometry Shortcuts", "Fast tricks for solving trigonometry problems", "_FTwDUXpG8s", "intermediate", "15:10", false},
	}

	stmt, err := db.Prepare(`
		INSERT INTO videos (
			subject_id, title, description, youtube_video_id, 
			thumbnail_url, duration, difficulty_level, tags, 
			view_count, is_premium, is_active, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), NOW())
	`)
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()

	count := 0
	for _, v := range videos {
		subjectID, ok := subjectMap[v.Subject]
		if !ok {
			// Try to find a subject that contains the name (partial match)
			found := false
			for name, id := range subjectMap {
				if name == v.Subject {
					subjectID = id
					found = true
					break
				}
			}
			if !found {
				// Default to first subject found or skip
				log.Printf("Subject not found: %s", v.Subject)
				continue
			}
		}

		_, err := stmt.Exec(
			subjectID,
			v.Title,
			v.Desc,
			v.YoutubeID,
			fmt.Sprintf("https://img.youtube.com/vi/%s/hqdefault.jpg", v.YoutubeID),
			v.Duration,
			v.Difficulty,
			"{education,exam}", // Go driver for Postgres array
			0,
			v.IsPremium,
			true,
		)
		if err != nil {
			log.Printf("Error inserting video %s: %v", v.Title, err)
		} else {
			count++
		}
	}

	fmt.Printf("Successfully seeded %d videos\n", count)
}
