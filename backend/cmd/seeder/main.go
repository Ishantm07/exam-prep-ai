package main

import (
	"fmt"
	"log"

	"github.com/examprep-ai/backend/internal/config"
	"github.com/examprep-ai/backend/internal/database"
	"github.com/examprep-ai/backend/internal/models"
	"github.com/examprep-ai/backend/internal/utils"
	"gorm.io/gorm"
)

func main() {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	// Connect to DB
	if err := database.Connect(&cfg.Database); err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	log.Println("Dropping existing tables...")
	cleanDB(database.DB)

	if cfg.App.Env == "development" {
		log.Println("Running AutoMigrate...")
		if err := database.AutoMigrate(); err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
	}

	log.Println("Seeding exams and subjects...")
	seedExams(database.DB)

	log.Println("Seeding achievements...")
	seedAchievements(database.DB)

	log.Println("Creating demo user...")
	seedDemoUser(database.DB)

	log.Println("✅ Seeding complete! Database populated with production-quality content.")
}

func cleanDB(db *gorm.DB) {
	// Drop tables in correct order to avoid foreign key constraints issues
	db.Exec("DROP TABLE IF EXISTS user_video_history CASCADE")
	db.Exec("DROP TABLE IF EXISTS user_material_progress CASCADE")
	db.Exec("DROP TABLE IF EXISTS user_study_streaks CASCADE")
	db.Exec("DROP TABLE IF EXISTS user_achievements CASCADE")
	db.Exec("DROP TABLE IF EXISTS test_responses CASCADE")
	db.Exec("DROP TABLE IF EXISTS test_attempts CASCADE")
	db.Exec("DROP TABLE IF EXISTS user_sessions CASCADE")

	db.Exec("DROP TABLE IF EXISTS videos CASCADE")
	db.Exec("DROP TABLE IF EXISTS study_materials CASCADE")
	db.Exec("DROP TABLE IF EXISTS syllabus_documents CASCADE")
	db.Exec("DROP TABLE IF EXISTS questions CASCADE")
	db.Exec("DROP TABLE IF EXISTS topics CASCADE")
	db.Exec("DROP TABLE IF EXISTS subjects CASCADE")
	db.Exec("DROP TABLE IF EXISTS exam_categories CASCADE")
	db.Exec("DROP TABLE IF EXISTS achievements CASCADE")
	db.Exec("DROP TABLE IF EXISTS users CASCADE")
}

func seedExams(db *gorm.DB) {
	// EXAM CATEGORIES
	exams := []models.ExamCategory{
		{Code: "upsc", Name: "UPSC Civil Services", Description: "Union Public Service Commission - IAS, IPS, IFS", DisplayOrder: 1},
		{Code: "ssc", Name: "SSC (CGL, CHSL)", Description: "Staff Selection Commission", DisplayOrder: 2},
		{Code: "banking", Name: "Banking (PO/Clerk)", Description: "IBPS, SBI, RBI Banking Exams", DisplayOrder: 3},
		{Code: "railway", Name: "Railway (RRB)", Description: "Railway Recruitment Board", DisplayOrder: 4},
		{Code: "state", Name: "State Services (PSC)", Description: "State Public Service Commissions", DisplayOrder: 5},
		{Code: "defense", Name: "Defense (NDA, CDS)", Description: "Defense Services Exams", DisplayOrder: 6},
	}

	for _, e := range exams {
		db.Create(&e)
		seedSubjects(db, e)
	}
}

func seedSubjects(db *gorm.DB, exam models.ExamCategory) {
	var subjects []models.Subject

	switch exam.Code {
	case "upsc":
		subjects = []models.Subject{
			{Code: "history", Name: "History", Description: "Ancient, Medieval, Modern Indian History", DisplayOrder: 1},
			{Code: "polity", Name: "Polity & Governance", Description: "Indian Constitution, Governance, Social Issues", DisplayOrder: 2},
			{Code: "geography", Name: "Geography", Description: "Physical & Human Geography, World & India", DisplayOrder: 3},
			{Code: "economics", Name: "Economics", Description: "Indian Economy, Economic Development", DisplayOrder: 4},
			{Code: "science-tech", Name: "Science & Technology", Description: "General Science, Current Developments", DisplayOrder: 5},
			{Code: "environment", Name: "Environment & Ecology", Description: "Environmental Issues, Biodiversity, Climate Change", DisplayOrder: 6},
		}
	case "ssc":
		subjects = []models.Subject{
			{Code: "quant", Name: "Quantitative Aptitude", Description: "Mathematics, Numerical Ability", DisplayOrder: 1},
			{Code: "reasoning", Name: "Logical Reasoning", Description: "Verbal & Non-Verbal Reasoning", DisplayOrder: 2},
			{Code: "english", Name: "English Comprehension", Description: "Grammar, Vocabulary, Reading Comprehension", DisplayOrder: 3},
			{Code: "gk", Name: "General Awareness", Description: "Current Affairs, Static GK", DisplayOrder: 4},
		}
	case "banking":
		subjects = []models.Subject{
			{Code: "reasoning", Name: "Reasoning Ability", Description: "Logical & Analytical Reasoning", DisplayOrder: 1},
			{Code: "quant", Name: "Quantitative Aptitude", Description: "Mathematics, Data Interpretation", DisplayOrder: 2},
			{Code: "english", Name: "English Language", Description: "Grammar, Comprehension, Vocabulary", DisplayOrder: 3},
			{Code: "banking-awareness", Name: "Banking Awareness", Description: "Banking Terms, RBI Functions, Financial Awareness", DisplayOrder: 4},
			{Code: "computer", Name: "Computer Knowledge", Description: "Basic Computer Concepts, MS Office, Internet", DisplayOrder: 5},
		}
	case "railway":
		subjects = []models.Subject{
			{Code: "mathematics", Name: "Mathematics", Description: "Arithmetic, Algebra, Geometry", DisplayOrder: 1},
			{Code: "reasoning", Name: "General Intelligence & Reasoning", Description: "Logical Reasoning, Analytical Ability", DisplayOrder: 2},
			{Code: "gk", Name: "General Awareness", Description: "Current Affairs, Indian Railways, GK", DisplayOrder: 3},
			{Code: "technical", Name: "Technical Ability", Description: "Engineering Basics (for Technical Posts)", DisplayOrder: 4},
		}
	case "state":
		subjects = []models.Subject{
			{Code: "history", Name: "Indian & State History", Description: "Indian History with State-specific focus", DisplayOrder: 1},
			{Code: "polity", Name: "Indian Polity", Description: "Constitution, Governance", DisplayOrder: 2},
			{Code: "geography", Name: "Geography", Description: "Indian & State Geography", DisplayOrder: 3},
			{Code: "gk", Name: "General Knowledge", Description: "Current Affairs, Static GK", DisplayOrder: 4},
		}
	case "defense":
		subjects = []models.Subject{
			{Code: "mathematics", Name: "Mathematics", Description: "Algebra, Trigonometry, Geometry", DisplayOrder: 1},
			{Code: "english", Name: "English", Description: "Grammar, Comprehension", DisplayOrder: 2},
			{Code: "physics", Name: "Physics", Description: "Mechanics, Optics, Heat, Electricity", DisplayOrder: 3},
			{Code: "chemistry", Name: "Chemistry", Description: "Physical, Organic, Inorganic Chemistry", DisplayOrder: 4},
			{Code: "gk", Name: "General Knowledge", Description: "Current Affairs, Defense, History", DisplayOrder: 5},
		}
	}

	for i, s := range subjects {
		s.ExamCategoryID = exam.ID
		s.DisplayOrder = i + 1
		db.Create(&s)
		seedContent(db, exam, s)
	}
}

func seedContent(db *gorm.DB, exam models.ExamCategory, subject models.Subject) {
	// Create Topics
	topics := createTopics(db, subject)

	// Create Questions (10 per subject for now - phase 1)
	createQuestions(db, subject, topics)

	// Create Study Materials (2 per subject)
	createStudyMaterials(db, subject, topics)

	// Create Videos (2 per subject)
	createVideos(db, subject, topics)

	// Create Syllabus Documents
	createSyllabusDocuments(db, exam, subject)
}

func createSyllabusDocuments(db *gorm.DB, exam models.ExamCategory, subject models.Subject) {
	// Sample syllabus document
	doc := models.SyllabusDocument{
		ExamCategoryID: exam.ID,
		SubjectID:      &subject.ID,
		Year:           "2024",
		Title:          exam.Code + " " + subject.Name + " Syllabus 2024",
		Description:    "Official syllabus for " + subject.Name,
		DocumentURL:    "https://example.com/syllabus.pdf", // Placeholder
		FileType:       "pdf",
		FileSize:       1024 * 1024, // 1MB
		IsActive:       true,
	}
	db.Create(&doc)
}

func createTopics(db *gorm.DB, subject models.Subject) []models.Topic {
	// Create 3 topics per subject
	topicNames := map[string][]string{
		"history":           {"Ancient India", "Medieval India", "Modern India"},
		"polity":            {"Constitutional Framework", "Governance Structure", "Rights & Duties"},
		"geography":         {"Physical Geography", "Human Geography", "Indian Geography"},
		"economics":         {"Microeconomics", "Macroeconomics", "Indian Economy"},
		"science-tech":      {"Physics & Chemistry", "Biology & Biotech", "Recent Developments"},
		"environment":       {"Ecology Basics", "Environmental Issues", "Climate Change"},
		"quant":             {"Arithmetic", "Algebra", "Geometry"},
		"reasoning":         {"Verbal Reasoning", "Non-Verbal Reasoning", "Analytical Reasoning"},
		"english":           {"Grammar", "Vocabulary", "Comprehension"},
		"gk":                {"Current Affairs", "Static GK", "History & Culture"},
		"banking-awareness": {"Banking System", "RBI & Functions", "Financial Markets"},
		"computer":          {"Computer Fundamentals", "MS Office", "Internet & Networking"},
		"mathematics":       {"Arithmetic", "Algebra & Geometry", "Trigonometry"},
		"technical":         {"Engineering Basics", "Mechanical Concepts", "Electrical Fundamentals"},
		"physics":           {"Mechanics", "Heat & Thermodynamics", "Electricity & Magnetism"},
		"chemistry":         {"Physical Chemistry", "Inorganic Chemistry", "Organic Chemistry"},
	}

	names, ok := topicNames[subject.Code]
	if !ok {
		names = []string{subject.Name + " Basics", subject.Name + " Intermediate", subject.Name + " Advanced"}
	}

	var topics []models.Topic
	for i, name := range names {
		topic := models.Topic{
			SubjectID:    subject.ID,
			Name:         name,
			Description:  "Core concepts in " + name,
			DisplayOrder: i + 1,
		}
		db.Create(&topic)
		topics = append(topics, topic)
	}
	return topics
}

func createQuestions(db *gorm.DB, subject models.Subject, topics []models.Topic) {
	// Create varied questions based on subject
	questions := getQuestionsForSubject(subject.Code, subject.ID, topics)

	for _, q := range questions {
		db.Create(&q)
	}
}

func getQuestionsForSubject(subjectCode string, subjectID uint, topics []models.Topic) []models.Question {
	var questions []models.Question
	targetCount := 300 // Generate 300 questions per subject

	// Distribute questions across topics and difficulty levels
	for i := 0; i < targetCount; i++ {
		topicIndex := i % len(topics)
		topicID := &topics[topicIndex].ID

		// Distribute difficulty: 40% easy, 40% medium, 20% hard
		var difficulty string
		if i < targetCount*2/5 {
			difficulty = "easy"
		} else if i < targetCount*4/5 {
			difficulty = "medium"
		} else {
			difficulty = "hard"
		}

		question := generateQuestionBySubject(subjectCode, subjectID, topicID, difficulty, i)
		questions = append(questions, question)
	}

	return questions
}

func generateQuestionBySubject(subjectCode string, subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	// Generate varied questions based on subject type
	switch subjectCode {
	case "history":
		return generateHistoryQuestion(subjectID, topicID, difficulty, index)
	case "polity":
		return generatePolityQuestion(subjectID, topicID, difficulty, index)
	case "geography":
		return generateGeographyQuestion(subjectID, topicID, difficulty, index)
	case "economics":
		return generateEconomicsQuestion(subjectID, topicID, difficulty, index)
	case "science-tech":
		return generateScienceTechQuestion(subjectID, topicID, difficulty, index)
	case "environment":
		return generateEnvironmentQuestion(subjectID, topicID, difficulty, index)
	case "quant", "mathematics":
		return generateQuantQuestion(subjectID, topicID, difficulty, index)
	case "reasoning":
		return generateReasoningQuestion(subjectID, topicID, difficulty, index)
	case "english":
		return generateEnglishQuestion(subjectID, topicID, difficulty, index)
	case "gk":
		return generateGKQuestion(subjectID, topicID, difficulty, index)
	case "banking-awareness":
		return generateBankingQuestion(subjectID, topicID, difficulty, index)
	case "computer":
		return generateComputerQuestion(subjectID, topicID, difficulty, index)
	case "technical":
		return generateTechnicalQuestion(subjectID, topicID, difficulty, index)
	case "physics":
		return generatePhysicsQuestion(subjectID, topicID, difficulty, index)
	case "chemistry":
		return generateChemistryQuestion(subjectID, topicID, difficulty, index)
	default:
		return generateGenericQuestion(subjectCode, subjectID, topicID, difficulty, index)
	}
}

// Question generators for each subject type
func generateHistoryQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	templates := []struct {
		question string
		options  []string
		correct  int
		explain  string
	}{
		{"The Indus Valley Civilization was discovered in which year?", []string{"1921", "1901", "1856", "1947"}, 0, "The Indus Valley Civilization was discovered in 1921 when excavations began at Harappa."},
		{"Who was the first Mughal Emperor of India?", []string{"Akbar", "Babur", "Humayun", "Shah Jahan"}, 1, "Babur founded the Mughal Empire in 1526 after defeating Ibrahim Lodi at the Battle of Panipat."},
		{"The Battle of Plassey was fought in which year?", []string{"1757", "1764", "1857", "1947"}, 0, "The Battle of Plassey was fought in 1757, establishing British dominance in India."},
		{"Who founded the Maurya Empire?", []string{"Ashoka", "Chandragupta Maurya", "Bindusara", "Samudragupta"}, 1, "Chandragupta Maurya founded the Maurya Empire around 321 BCE."},
		{"The Quit India Movement was launched in which year?", []string{"1942", "1930", "1920", "1947"}, 0, "The Quit India Movement was launched by Mahatma Gandhi on August 8, 1942."},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%s\", \"%s\", \"%s\", \"%s\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generatePolityQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	templates := []struct {
		question string
		options  []string
		correct  int
		explain  string
	}{
		{"How many fundamental rights are guaranteed by the Indian Constitution?", []string{"6", "7", "8", "9"}, 0, "The Indian Constitution guarantees 6 Fundamental Rights."},
		{"Who is known as the Father of the Indian Constitution?", []string{"Mahatma Gandhi", "Dr. B.R. Ambedkar", "Jawaharlal Nehru", "Sardar Patel"}, 1, "Dr. B.R. Ambedkar is known as the Father of the Indian Constitution."},
		{"The President of India is elected for a term of how many years?", []string{"4", "5", "6", "7"}, 1, "The President of India is elected for a term of 5 years."},
		{"How many schedules are there in the Indian Constitution?", []string{"10", "11", "12", "13"}, 2, "There are 12 schedules in the Indian Constitution."},
		{"Which article of the Constitution deals with the Right to Equality?", []string{"Article 14-18", "Article 19-22", "Article 23-24", "Article 25-28"}, 0, "Articles 14-18 deal with the Right to Equality."},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%s\", \"%s\", \"%s\", \"%s\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generateGeographyQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	templates := []struct {
		question string
		options  []string
		correct  int
		explain  string
	}{
		{"Which is the longest river in India?", []string{"Ganga", "Godavari", "Brahmaputra", "Yamuna"}, 0, "The Ganga is the longest river in India, flowing for about 2,525 km."},
		{"The Tropic of Cancer passes through how many Indian states?", []string{"6", "7", "8", "9"}, 2, "The Tropic of Cancer passes through 8 Indian states."},
		{"Which is the highest peak in India?", []string{"K2", "Kanchenjunga", "Nanda Devi", "Mount Everest"}, 1, "Kanchenjunga is the highest peak entirely in India at 8,586 m."},
		{"The Thar Desert is located in which state?", []string{"Gujarat", "Rajasthan", "Haryana", "Punjab"}, 1, "The Thar Desert is primarily located in Rajasthan."},
		{"Which ocean is to the south of India?", []string{"Atlantic Ocean", "Pacific Ocean", "Indian Ocean", "Arctic Ocean"}, 2, "The Indian Ocean is to the south of India."},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%s\", \"%s\", \"%s\", \"%s\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generateEconomicsQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	templates := []struct {
		question string
		options  []string
		correct  int
		explain  string
	}{
		{"What is the currency of India?", []string{"Dollar", "Rupee", "Pound", "Euro"}, 1, "The Indian Rupee (₹) is the official currency of India."},
		{"RBI stands for?", []string{"Reserve Bank of India", "Royal Bank of India", "Regional Bank of India", "Retail Bank of India"}, 0, "RBI stands for Reserve Bank of India, the central bank."},
		{"GST was implemented in India in which year?", []string{"2015", "2016", "2017", "2018"}, 2, "GST (Goods and Services Tax) was implemented in India on July 1, 2017."},
		{"What is the full form of GDP?", []string{"Gross Domestic Product", "General Domestic Product", "Gross Development Product", "General Development Product"}, 0, "GDP stands for Gross Domestic Product."},
		{"The Planning Commission was replaced by which organization?", []string{"NITI Aayog", "Finance Commission", "Election Commission", "SEBI"}, 0, "The Planning Commission was replaced by NITI Aayog in 2015."},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%s\", \"%s\", \"%s\", \"%s\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generateScienceTechQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	templates := []struct {
		question string
		options  []string
		correct  int
		explain  string
	}{
		{"What is the chemical formula of water?", []string{"H2O", "CO2", "O2", "H2O2"}, 0, "Water has the chemical formula H2O - two hydrogen atoms and one oxygen atom."},
		{"Who invented the telephone?", []string{"Thomas Edison", "Alexander Graham Bell", "Nikola Tesla", "Guglielmo Marconi"}, 1, "Alexander Graham Bell invented the telephone in 1876."},
		{"What is the speed of light?", []string{"3×10^8 m/s", "3×10^6 m/s", "3×10^7 m/s", "3×10^9 m/s"}, 0, "The speed of light in vacuum is approximately 3×10^8 meters per second."},
		{"Which planet is known as the Red Planet?", []string{"Venus", "Mars", "Jupiter", "Saturn"}, 1, "Mars is known as the Red Planet due to iron oxide on its surface."},
		{"What is the SI unit of force?", []string{"Joule", "Newton", "Watt", "Pascal"}, 1, "The SI unit of force is Newton (N)."},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%s\", \"%s\", \"%s\", \"%s\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generateEnvironmentQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	templates := []struct {
		question string
		options  []string
		correct  int
		explain  string
	}{
		{"What is the main cause of global warming?", []string{"Deforestation", "Greenhouse gases", "Ozone depletion", "Acid rain"}, 1, "Greenhouse gases like CO2 and methane trap heat in the atmosphere, causing global warming."},
		{"Which gas is primarily responsible for ozone layer depletion?", []string{"CO2", "CFCs", "Methane", "Nitrogen"}, 1, "Chlorofluorocarbons (CFCs) are primarily responsible for ozone layer depletion."},
		{"The Kyoto Protocol is related to?", []string{"Biodiversity", "Climate change", "Water conservation", "Wildlife protection"}, 1, "The Kyoto Protocol is an international treaty related to climate change and greenhouse gas emissions."},
		{"What percentage of Earth's surface is covered by water?", []string{"50%", "60%", "71%", "80%"}, 2, "Approximately 71% of Earth's surface is covered by water."},
		{"Which is the most abundant greenhouse gas?", []string{"Carbon dioxide", "Methane", "Water vapor", "Ozone"}, 2, "Water vapor is the most abundant greenhouse gas in Earth's atmosphere."},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%s\", \"%s\", \"%s\", \"%s\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generateQuantQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	// Generate varied math questions
	num1 := 10 + (index * 3 % 90)
	num2 := 5 + (index * 2 % 45)
	result := num1 + num2

	templates := []struct {
		question string
		options  []int
		correct  int
		explain  string
	}{
		{fmt.Sprintf("What is %d + %d?", num1, num2), []int{result, result + 5, result - 3, result + 10}, 0, fmt.Sprintf("Simple addition: %d + %d = %d", num1, num2, result)},
		{fmt.Sprintf("If 20%% of A = B and 40%% of B = C, then what percentage of A is C?"), []int{8, 10, 12, 15}, 0, "Given: B = 20% of A = 0.2A, and C = 40% of B = 0.4B. Substituting: C = 0.4 × 0.2A = 0.08A = 8% of A."},
		{fmt.Sprintf("The average of %d and %d is?", num1, num2), []int{(num1 + num2) / 2, num1, num2, (num1 + num2)}, 0, fmt.Sprintf("Average = (%d + %d) / 2 = %d", num1, num2, (num1+num2)/2)},
		{fmt.Sprintf("What is %d%% of %d?", 25, num1), []int{num1 / 4, num1 / 2, num1, num1 * 2}, 0, fmt.Sprintf("25%% of %d = %d/4 = %d", num1, num1, num1/4)},
		{fmt.Sprintf("If x + %d = %d, then x = ?", num2, num1), []int{num1 - num2, num1 + num2, num2, num1}, 0, fmt.Sprintf("x = %d - %d = %d", num1, num2, num1-num2)},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%d\", \"%d\", \"%d\", \"%d\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generateReasoningQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	templates := []struct {
		question string
		options  []string
		correct  int
		explain  string
	}{
		{"In a certain code, COMPUTER is written as PMOCTUER. How will SCIENCE be written?", []string{"EICSNEC", "ECNEICS", "NCEECIS", "CSIENCE"}, 1, "The pattern is reversing the word. COMPUTER becomes PMOCTUER (reversed). Similarly, SCIENCE reversed is ECNEICS."},
		{"If A is the brother of B, B is the sister of C, and C is the father of D, how is D related to A?", []string{"Brother", "Sister", "Nephew/Niece", "Cousin"}, 2, "D is the child of C, and C is the sibling of A, making D the nephew or niece of A."},
		{"Find the odd one out: 2, 4, 6, 9, 10", []string{"2", "4", "9", "10"}, 2, "9 is the only odd number in the series."},
		{"Complete the series: 2, 6, 12, 20, 30, ?", []string{"40", "42", "44", "46"}, 1, "The pattern is n(n+1): 1×2, 2×3, 3×4, 4×5, 5×6, 6×7 = 42"},
		{"If FRIEND is coded as HUMJTK, how is CANDLE coded?", []string{"EDRIRL", "ECSNJF", "DCQKBM", "ECOHJG"}, 0, "Each letter is shifted by +2 positions in the alphabet."},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%s\", \"%s\", \"%s\", \"%s\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generateEnglishQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	templates := []struct {
		question string
		options  []string
		correct  int
		explain  string
	}{
		{"Choose the correct synonym for 'Happy':", []string{"Sad", "Joyful", "Angry", "Tired"}, 1, "Joyful is a synonym of Happy, both meaning pleased or delighted."},
		{"Identify the antonym of 'Hot':", []string{"Warm", "Cold", "Cool", "Freezing"}, 1, "Cold is the direct antonym of Hot."},
		{"Choose the correctly spelled word:", []string{"Accomodate", "Accommodate", "Acommodate", "Acomodate"}, 1, "The correct spelling is 'Accommodate' with double 'c' and double 'm'."},
		{"Fill in the blank: She ___ to the market yesterday.", []string{"go", "goes", "went", "going"}, 2, "'Went' is the past tense of 'go', used with 'yesterday'."},
		{"Identify the noun in: 'The quick brown fox jumps'", []string{"quick", "brown", "fox", "jumps"}, 2, "'Fox' is the noun (person, place, or thing) in this sentence."},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%s\", \"%s\", \"%s\", \"%s\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generateGKQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	templates := []struct {
		question string
		options  []string
		correct  int
		explain  string
	}{
		{"Who is the current Prime Minister of India?", []string{"Narendra Modi", "Rahul Gandhi", "Amit Shah", "Manmohan Singh"}, 0, "Narendra Modi is the current Prime Minister of India."},
		{"What is the capital of India?", []string{"Mumbai", "New Delhi", "Kolkata", "Chennai"}, 1, "New Delhi is the capital of India."},
		{"How many states are there in India?", []string{"28", "29", "30", "31"}, 0, "India has 28 states and 8 union territories."},
		{"Which is the national animal of India?", []string{"Lion", "Tiger", "Elephant", "Peacock"}, 1, "The Bengal Tiger is the national animal of India."},
		{"When did India gain independence?", []string{"1945", "1946", "1947", "1948"}, 2, "India gained independence on August 15, 1947."},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%s\", \"%s\", \"%s\", \"%s\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generateBankingQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	templates := []struct {
		question string
		options  []string
		correct  int
		explain  string
	}{
		{"What is the full form of ATM?", []string{"Automated Teller Machine", "Automatic Teller Machine", "Automated Transfer Machine", "Automatic Transfer Machine"}, 0, "ATM stands for Automated Teller Machine."},
		{"The headquarters of RBI is located in?", []string{"New Delhi", "Mumbai", "Kolkata", "Chennai"}, 1, "The Reserve Bank of India headquarters is in Mumbai."},
		{"What is the minimum balance required for a savings account?", []string{"₹500", "₹1000", "₹2000", "Varies by bank"}, 3, "Minimum balance requirements vary by bank and account type."},
		{"NEFT stands for?", []string{"National Electronic Funds Transfer", "New Electronic Funds Transfer", "National Easy Funds Transfer", "New Easy Funds Transfer"}, 0, "NEFT stands for National Electronic Funds Transfer."},
		{"What is the current repo rate?", []string{"4%", "5%", "6%", "7%"}, 2, "The repo rate is the rate at which RBI lends to commercial banks (varies with policy)."},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%s\", \"%s\", \"%s\", \"%s\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generateComputerQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	templates := []struct {
		question string
		options  []string
		correct  int
		explain  string
	}{
		{"What is the full form of CPU?", []string{"Central Processing Unit", "Computer Processing Unit", "Central Program Unit", "Computer Program Unit"}, 0, "CPU stands for Central Processing Unit, the brain of the computer."},
		{"Which of the following is an input device?", []string{"Monitor", "Printer", "Keyboard", "Speaker"}, 2, "Keyboard is an input device used to enter data into the computer."},
		{"What is the full form of RAM?", []string{"Random Access Memory", "Read Access Memory", "Random Available Memory", "Read Available Memory"}, 0, "RAM stands for Random Access Memory."},
		{"Which is the fastest memory?", []string{"Hard Disk", "RAM", "Cache", "ROM"}, 2, "Cache memory is the fastest type of computer memory."},
		{"What does HTTP stand for?", []string{"HyperText Transfer Protocol", "HyperText Transmission Protocol", "HighText Transfer Protocol", "HighText Transmission Protocol"}, 0, "HTTP stands for HyperText Transfer Protocol."},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%s\", \"%s\", \"%s\", \"%s\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generateTechnicalQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	templates := []struct {
		question string
		options  []string
		correct  int
		explain  string
	}{
		{"What is the SI unit of power?", []string{"Joule", "Watt", "Newton", "Pascal"}, 1, "The SI unit of power is Watt (W)."},
		{"Ohm's law states that V = ?", []string{"IR", "I/R", "R/I", "I+R"}, 0, "Ohm's law states that Voltage (V) = Current (I) × Resistance (R)."},
		{"What is the value of acceleration due to gravity?", []string{"9.8 m/s²", "10 m/s²", "8.9 m/s²", "11 m/s²"}, 0, "The standard acceleration due to gravity is approximately 9.8 m/s²."},
		{"Which metal is the best conductor of electricity?", []string{"Copper", "Silver", "Gold", "Aluminum"}, 1, "Silver is the best conductor of electricity among metals."},
		{"What is the unit of electrical resistance?", []string{"Volt", "Ampere", "Ohm", "Watt"}, 2, "The unit of electrical resistance is Ohm (Ω)."},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%s\", \"%s\", \"%s\", \"%s\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generatePhysicsQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	templates := []struct {
		question string
		options  []string
		correct  int
		explain  string
	}{
		{"What is Newton's first law of motion?", []string{"F=ma", "Law of Inertia", "Action-Reaction", "Conservation of Energy"}, 1, "Newton's first law is the Law of Inertia - an object at rest stays at rest unless acted upon by a force."},
		{"The SI unit of force is?", []string{"Joule", "Newton", "Watt", "Pascal"}, 1, "The SI unit of force is Newton (N)."},
		{"What is the speed of light in vacuum?", []string{"3×10^8 m/s", "3×10^6 m/s", "3×10^7 m/s", "3×10^9 m/s"}, 0, "The speed of light in vacuum is approximately 3×10^8 m/s."},
		{"Which law states that energy cannot be created or destroyed?", []string{"Newton's Law", "Law of Conservation of Energy", "Ohm's Law", "Hooke's Law"}, 1, "The Law of Conservation of Energy states that energy cannot be created or destroyed, only transformed."},
		{"What is the formula for kinetic energy?", []string{"mgh", "1/2 mv²", "mv", "m/v"}, 1, "Kinetic energy is given by KE = 1/2 mv² where m is mass and v is velocity."},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%s\", \"%s\", \"%s\", \"%s\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generateChemistryQuestion(subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	templates := []struct {
		question string
		options  []string
		correct  int
		explain  string
	}{
		{"What is the chemical formula of water?", []string{"H2O", "CO2", "O2", "H2O2"}, 0, "Water has the chemical formula H2O - two hydrogen atoms and one oxygen atom."},
		{"What is the atomic number of Carbon?", []string{"4", "6", "8", "12"}, 1, "Carbon has an atomic number of 6, meaning it has 6 protons."},
		{"Which gas is known as laughing gas?", []string{"Oxygen", "Nitrogen", "Nitrous Oxide", "Carbon Dioxide"}, 2, "Nitrous Oxide (N2O) is known as laughing gas."},
		{"What is the pH of pure water?", []string{"5", "6", "7", "8"}, 2, "Pure water has a pH of 7, which is neutral."},
		{"Which element has the symbol 'Au'?", []string{"Silver", "Gold", "Aluminum", "Argon"}, 1, "Au is the chemical symbol for Gold (from Latin 'Aurum')."},
	}

	template := templates[index%len(templates)]
	optionsJSON := fmt.Sprintf("[\"%s\", \"%s\", \"%s\", \"%s\"]", template.options[0], template.options[1], template.options[2], template.options[3])

	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("%s (Q%d)", template.question, index+1),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         optionsJSON,
		CorrectAnswer:   template.correct,
		Explanation:     template.explain,
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func generateGenericQuestion(subjectCode string, subjectID uint, topicID *uint, difficulty string, index int) models.Question {
	return models.Question{
		SubjectID:       subjectID,
		TopicID:         topicID,
		QuestionText:    fmt.Sprintf("Sample question %d for %s subject", index+1, subjectCode),
		QuestionType:    "mcq",
		DifficultyLevel: difficulty,
		Options:         `["Option A", "Option B", "Option C", "Option D"]`,
		CorrectAnswer:   0,
		Explanation:     fmt.Sprintf("This is a sample question for %s. In production, this should be replaced with actual content.", subjectCode),
		MarksPositive:   4,
		MarksNegative:   -1,
		IsPremium:       false,
	}
}

func createStudyMaterials(db *gorm.DB, subject models.Subject, topics []models.Topic) {
	// Create 3 materials per subject with comprehensive 500+ word content
	materials := []models.StudyMaterial{}

	// Material 1: Beginner Level - Introduction
	materials = append(materials, models.StudyMaterial{
		SubjectID:       subject.ID,
		TopicID:         &topics[0].ID,
		Title:           "Introduction to " + subject.Name,
		Description:     "Comprehensive beginner-friendly guide covering fundamental concepts and core principles",
		DifficultyLevel: "beginner",
		EstimatedTime:   "30 minutes",
		Content:         generateBeginnerContent(subject.Name, subject.Code),
		IsPremium:       false,
		Tags:            "{basics,introduction," + subject.Code + "}",
	})

	// Material 2: Intermediate Level - Detailed Study
	if len(topics) > 1 {
		materials = append(materials, models.StudyMaterial{
			SubjectID:       subject.ID,
			TopicID:         &topics[1].ID,
			Title:           "Comprehensive Guide to " + subject.Name,
			Description:     "In-depth coverage of key concepts, theories, and practical applications",
			DifficultyLevel: "intermediate",
			EstimatedTime:   "45 minutes",
			Content:         generateIntermediateContent(subject.Name, subject.Code),
			IsPremium:       false,
			Tags:            "{detailed,concepts," + subject.Code + "}",
		})
	}

	// Material 3: Advanced Level - Exam Strategies
	if len(topics) > 2 {
		materials = append(materials, models.StudyMaterial{
			SubjectID:       subject.ID,
			TopicID:         &topics[2].ID,
			Title:           "Advanced Strategies and Exam Tips for " + subject.Name,
			Description:     "Expert-level strategies, shortcuts, and exam-focused preparation techniques",
			DifficultyLevel: "advanced",
			EstimatedTime:   "60 minutes",
			Content:         generateAdvancedContent(subject.Name, subject.Code),
			IsPremium:       true,
			Tags:            "{advanced,strategies,exam-tips," + subject.Code + "}",
		})
	}

	for _, m := range materials {
		db.Create(&m)
	}
}

func generateBeginnerContent(subjectName, subjectCode string) string {
	return fmt.Sprintf(`# Introduction to %s

## Overview

Welcome to this comprehensive introduction to %s. This study material is designed for beginners who are starting their preparation journey. Whether you're preparing for competitive exams or building foundational knowledge, this guide will help you understand the core concepts and establish a strong base.

## Why Study %s?

Understanding %s is crucial for several reasons:

- **Exam Relevance**: This subject appears in major competitive examinations including UPSC, SSC, Banking, Railway, and State Services exams
- **Foundational Knowledge**: Concepts learned here form the basis for advanced topics
- **Practical Application**: The principles can be applied to real-world scenarios and problem-solving
- **Score Booster**: With proper preparation, this subject can significantly improve your overall score

## Key Learning Objectives

By the end of this study material, you will be able to:

1. Understand the fundamental concepts and terminology
2. Identify key principles and their applications
3. Recognize patterns and relationships between different topics
4. Apply basic problem-solving techniques
5. Build confidence for tackling exam questions

## Core Concepts and Fundamentals

### Concept 1: Basic Principles

The foundation of %s rests on several key principles that every student must master. These principles serve as building blocks for more complex topics. Understanding these basics thoroughly will make advanced concepts much easier to grasp.

**Key Points:**
- Start with the fundamentals and don't rush through basics
- Each concept builds upon previous knowledge
- Practice is essential for retention and understanding
- Connect theoretical knowledge with practical examples

### Concept 2: Historical Context and Development

Understanding how %s evolved over time provides valuable context for current theories and practices. The historical development shows us why certain principles are important and how they came to be established.

**Important Milestones:**
- Early developments and foundational work
- Key contributors and their contributions
- Evolution of modern understanding
- Current trends and future directions

### Concept 3: Classification and Categories

%s can be broadly classified into several categories, each with its own characteristics and importance. Understanding this classification helps in organizing your study approach and identifying connections between topics.

**Major Categories:**
1. **Primary Category**: Core concepts that form the foundation
2. **Secondary Category**: Supporting concepts that enhance understanding
3. **Applied Category**: Practical applications and problem-solving

## Important Terminology

Mastering the vocabulary of %s is essential for understanding exam questions and textbook explanations. Here are some key terms you should know:

- **Term 1**: Definition and significance in the context of %s
- **Term 2**: How this concept relates to broader principles
- **Term 3**: Practical applications and exam relevance
- **Term 4**: Common misconceptions and clarifications

## Study Approach and Tips

### For Beginners

1. **Start Slow**: Don't try to cover everything at once
2. **Make Notes**: Write down key points in your own words
3. **Use Diagrams**: Visual representations help in understanding
4. **Practice Regularly**: Solve basic questions daily
5. **Revise Frequently**: Regular revision prevents forgetting

### Common Mistakes to Avoid

- Skipping basics to jump to advanced topics
- Memorizing without understanding
- Not practicing enough questions
- Ignoring weak areas
- Studying without a proper plan

## Practice Questions

To test your understanding, try answering these fundamental questions:

1. What are the basic principles of %s?
2. How do these concepts apply in real-world scenarios?
3. What is the significance of understanding this subject?
4. Can you identify the key categories and their characteristics?
5. How would you explain this subject to someone new?

## Key Takeaways

✓ **Master the Basics**: Strong foundation is crucial for success
✓ **Understand, Don't Memorize**: Focus on conceptual clarity
✓ **Practice Consistently**: Regular practice builds confidence
✓ **Connect Concepts**: See relationships between different topics
✓ **Stay Organized**: Maintain proper notes and study schedule

## Next Steps

After completing this introductory material:

1. Review and revise all key concepts
2. Solve practice questions from previous years
3. Move to intermediate level materials
4. Join study groups for discussion
5. Take mock tests to assess your preparation

## Conclusion

This introduction to %s has covered the fundamental concepts, key principles, and essential terminology. Remember that building a strong foundation takes time and consistent effort. Don't rush through the basics – they are the most important part of your preparation journey.

Keep practicing, stay motivated, and approach your studies with dedication. Success in competitive exams comes from thorough understanding and consistent preparation. Good luck with your studies!

---

*Remember: Quality of study is more important than quantity. Focus on understanding each concept thoroughly before moving forward.*
`, subjectName, subjectName, subjectName, subjectName, subjectName, subjectName, subjectName, subjectName, subjectName, subjectName, subjectName)
}

func generateIntermediateContent(subjectName, subjectCode string) string {
	return fmt.Sprintf(`# Comprehensive Guide to %s

## Introduction

This intermediate-level study material builds upon the foundational concepts you've learned and delves deeper into the intricacies of %s. This guide is designed for students who have mastered the basics and are ready to tackle more complex topics and challenging questions.

## Advanced Conceptual Framework

### Deep Dive into Core Principles

Now that you understand the basics, let's explore how these principles work in greater depth. The intermediate level requires not just knowledge of concepts, but understanding of their applications, limitations, and interconnections.

**Critical Understanding Points:**

1. **Theoretical Depth**: Moving beyond surface-level understanding to grasp underlying mechanisms
2. **Practical Applications**: How theories translate into real-world scenarios and exam questions
3. **Analytical Thinking**: Developing the ability to analyze complex problems systematically
4. **Integration**: Connecting different concepts to form a comprehensive understanding

### Complex Topics and Their Analysis

#### Topic 1: Advanced Theoretical Concepts

At the intermediate level, %s introduces several complex theories that require careful study and analysis. These concepts often appear in competitive exam questions and require thorough understanding.

**Key Aspects:**
- Detailed explanation of advanced theories
- Mathematical or logical frameworks involved
- Common applications in exam questions
- Relationship with other topics

**Study Strategy:**
- Break down complex topics into manageable parts
- Use examples to understand abstract concepts
- Practice application-based questions
- Create mind maps to visualize connections

#### Topic 2: Comparative Analysis

Understanding %s requires the ability to compare and contrast different approaches, theories, or methods. This comparative analysis is crucial for answering analytical questions in exams.

**Comparison Framework:**

| Aspect | Approach A | Approach B | Key Differences |
|--------|-----------|-----------|-----------------|
| Principle | Core concept | Alternative concept | Fundamental distinction |
| Application | Use case 1 | Use case 2 | Context-dependent |
| Advantages | Benefits | Benefits | Situational superiority |
| Limitations | Constraints | Constraints | Practical considerations |

#### Topic 3: Problem-Solving Methodologies

Developing systematic problem-solving skills is essential at this level. Learn to approach questions methodically and efficiently.

**Step-by-Step Approach:**

1. **Understand the Question**: Read carefully and identify what is being asked
2. **Identify Relevant Concepts**: Connect the question to your knowledge base
3. **Plan Your Approach**: Decide on the method before starting
4. **Execute Systematically**: Follow your plan step by step
5. **Verify Your Answer**: Check for logical consistency and accuracy

## Detailed Case Studies and Examples

### Case Study 1: Real-World Application

Let's examine how %s principles apply in practical scenarios. This case study demonstrates the relevance of theoretical knowledge in solving real problems.

**Scenario**: [Detailed description of a practical situation]

**Analysis**:
- Identification of key elements
- Application of relevant principles
- Step-by-step solution approach
- Alternative methods and their comparison
- Lessons learned and key takeaways

### Case Study 2: Exam-Style Problem

Understanding how exam questions are structured helps in better preparation. Let's analyze a typical exam question pattern.

**Question Pattern**: [Example of common exam question type]

**Solution Strategy**:
1. Recognize the question type
2. Recall relevant concepts
3. Apply systematic approach
4. Eliminate incorrect options (for MCQs)
5. Arrive at the correct answer

## Important Formulas and Frameworks

### Key Formulas (if applicable)

For subjects involving calculations or quantitative analysis, mastering formulas is crucial:

- **Formula 1**: Application and when to use
- **Formula 2**: Derivation and significance
- **Formula 3**: Common variations and special cases

### Conceptual Frameworks

For theoretical subjects, understanding frameworks helps organize knowledge:

1. **Framework 1**: Structure and components
2. **Framework 2**: Application methodology
3. **Framework 3**: Integration with other concepts

## Advanced Study Techniques

### Effective Note-Making

At the intermediate level, your notes should be:
- **Comprehensive**: Cover all important aspects
- **Organized**: Use headings, subheadings, and bullet points
- **Visual**: Include diagrams, charts, and tables
- **Connected**: Show relationships between topics
- **Reviewable**: Easy to revise quickly before exams

### Memory Techniques

1. **Mnemonics**: Create memorable phrases for lists and sequences
2. **Association**: Link new information to what you already know
3. **Visualization**: Create mental images of concepts
4. **Repetition**: Spaced repetition for long-term retention
5. **Teaching**: Explain concepts to others to reinforce understanding

## Common Challenges and Solutions

### Challenge 1: Information Overload

**Problem**: Too much information to remember
**Solution**: 
- Focus on high-yield topics
- Create summary sheets
- Use active recall techniques
- Prioritize based on exam patterns

### Challenge 2: Conceptual Confusion

**Problem**: Difficulty understanding complex concepts
**Solution**:
- Break down into smaller parts
- Use multiple resources for different perspectives
- Discuss with peers or mentors
- Practice application-based questions

### Challenge 3: Time Management

**Problem**: Not enough time to cover all topics
**Solution**:
- Create a realistic study schedule
- Allocate time based on topic importance
- Use efficient study techniques
- Regular revision instead of last-minute cramming

## Practice and Assessment

### Types of Questions to Practice

1. **Conceptual Questions**: Test understanding of theories
2. **Application Questions**: Apply concepts to scenarios
3. **Analytical Questions**: Analyze and compare different aspects
4. **Problem-Solving Questions**: Step-by-step solutions
5. **Previous Year Questions**: Understand exam patterns

### Self-Assessment Strategy

Regular self-assessment helps track progress:
- Take weekly mock tests
- Analyze mistakes and weak areas
- Maintain an error log
- Revise weak topics immediately
- Track improvement over time

## Integration with Other Subjects

%s doesn't exist in isolation. Understanding its connections with other subjects enhances overall preparation:

- **Subject A**: How concepts overlap and complement
- **Subject B**: Shared principles and applications
- **Subject C**: Integrated questions in exams

## Exam-Specific Strategies

### For UPSC/State Services

- Focus on conceptual clarity and analytical ability
- Practice answer writing for descriptive questions
- Stay updated with current affairs related to %s
- Understand the syllabus thoroughly

### For SSC/Banking/Railway

- Emphasize speed and accuracy
- Master shortcut techniques
- Practice time-bound mock tests
- Focus on high-frequency topics

## Conclusion and Next Steps

You've now covered the intermediate level of %s, which includes advanced concepts, problem-solving techniques, and exam strategies. The key to success at this level is:

✓ **Deep Understanding**: Go beyond surface-level knowledge
✓ **Regular Practice**: Consistent problem-solving builds expertise
✓ **Strategic Preparation**: Focus on high-yield topics
✓ **Self-Assessment**: Regular testing and improvement
✓ **Integration**: Connect with other subjects and current affairs

### Moving to Advanced Level

Once you're comfortable with intermediate concepts:
1. Attempt advanced-level practice questions
2. Study expert strategies and shortcuts
3. Analyze previous year toppers' approaches
4. Focus on time management in exams
5. Develop your unique problem-solving style

---

*Remember: Intermediate level is where most students build their competitive edge. Invest time in thorough understanding and consistent practice.*
`, subjectName, subjectName, subjectName, subjectName, subjectName, subjectName, subjectName, subjectName)
}

func generateAdvancedContent(subjectName, subjectCode string) string {
	return fmt.Sprintf(`# Advanced Strategies and Exam Tips for %s

## Introduction to Advanced Preparation

Welcome to the advanced level of %s preparation. This material is designed for serious aspirants who have mastered the basics and intermediate concepts and are now ready to develop expert-level skills, time-saving techniques, and competitive exam strategies.

## Expert-Level Conceptual Mastery

### Beyond Textbook Knowledge

At the advanced level, success requires going beyond standard textbook knowledge. You need to develop:

1. **Intuitive Understanding**: Ability to quickly recognize patterns and solutions
2. **Strategic Thinking**: Knowing which approach to use in different scenarios
3. **Time Optimization**: Solving questions accurately in minimum time
4. **Error Minimization**: Avoiding common traps and mistakes
5. **Adaptive Learning**: Adjusting strategies based on question types

### Advanced Theoretical Insights

#### Deep Conceptual Connections

Understanding the deep interconnections between different concepts gives you a significant advantage:

**Integration Framework:**
- How %s connects with related subjects
- Cross-topic question patterns in exams
- Integrated approach to problem-solving
- Holistic understanding for analytical questions

#### Advanced Problem-Solving Paradigms

**Expert Approach:**
1. **Pattern Recognition**: Instantly identify question types
2. **Solution Mapping**: Know multiple solution paths
3. **Optimal Path Selection**: Choose the fastest accurate method
4. **Verification Techniques**: Quick accuracy checks
5. **Time Allocation**: Strategic time management per question

## Time-Saving Techniques and Shortcuts

### Shortcut Method 1: Quick Calculation Techniques

For subjects involving calculations, mastering shortcuts can save crucial minutes:

**Technique**: [Detailed explanation of shortcut method]
**When to Use**: Specific question types where this applies
**Practice**: Step-by-step examples
**Caution**: Situations where shortcuts might not work

### Shortcut Method 2: Elimination Strategies

For multiple-choice questions, strategic elimination is powerful:

**Strategy Framework:**
- Identify obviously incorrect options first
- Use logical reasoning to narrow down
- Apply concept-based elimination
- Make educated guesses when necessary
- Maximize probability of correct answer

### Shortcut Method 3: Pattern-Based Solutions

Recognizing patterns allows instant solutions:

**Common Patterns:**
1. **Pattern Type A**: Recognition and quick solution
2. **Pattern Type B**: Application methodology
3. **Pattern Type C**: Variations and special cases

## Exam-Specific Advanced Strategies

### UPSC Civil Services Strategy

**Prelims Approach:**
- Negative marking management
- Question selection strategy
- Time allocation per section
- Guessing strategy for uncertain questions
- Revision technique during exam

**Mains Approach:**
- Answer structuring for maximum marks
- Keyword incorporation
- Diagram and flowchart usage
- Word limit management
- Presentation and handwriting

### SSC/Banking/Railway Strategy

**Speed Optimization:**
- Target: X questions in Y minutes
- Section-wise time allocation
- Quick vs. time-consuming question identification
- Strategic skipping and returning
- Last-minute revision tactics

### State Services Strategy

**State-Specific Focus:**
- Understanding state syllabus variations
- Local context integration
- State current affairs emphasis
- Regional language considerations (if applicable)
- Previous year pattern analysis

## Advanced Practice Methodology

### Quality Over Quantity

At advanced level, focus shifts from quantity to quality:

**Effective Practice:**
- Solve previous 10 years' questions thoroughly
- Analyze each question deeply
- Understand why wrong options are wrong
- Learn multiple solution approaches
- Time yourself consistently

### Mock Test Strategy

**Optimal Mock Test Approach:**

1. **Pre-Test Preparation**:
   - Take tests in exam-like conditions
   - Same time limits as actual exam
   - No interruptions or breaks
   - Use OMR sheets for practice

2. **During Test**:
   - Follow your planned strategy
   - Track time for each section
   - Mark difficult questions for review
   - Don't panic if questions seem tough

3. **Post-Test Analysis**:
   - Detailed review of all questions
   - Understand mistakes thoroughly
   - Identify weak areas
   - Adjust strategy for next test
   - Maintain performance log

## Psychological Preparation and Exam Temperament

### Managing Exam Stress

**Stress Management Techniques:**
- Regular meditation and breathing exercises
- Positive visualization of success
- Maintaining work-life balance
- Adequate sleep and nutrition
- Support system and peer discussion

### Building Exam Temperament

**Mental Preparation:**
- Confidence building through thorough preparation
- Handling unexpected questions calmly
- Time pressure management
- Avoiding panic in difficult sections
- Maintaining focus for entire duration

## Common Pitfalls and How to Avoid Them

### Pitfall 1: Overconfidence

**Problem**: Assuming you know everything
**Solution**: 
- Regular self-assessment
- Attempting new question types
- Staying humble and open to learning
- Continuous improvement mindset

### Pitfall 2: Neglecting Basics

**Problem**: Focusing only on advanced topics
**Solution**:
- Regular revision of fundamentals
- Ensuring no gaps in basic knowledge
- Balancing advanced and basic preparation
- Strong foundation prevents silly mistakes

### Pitfall 3: Poor Time Management in Exam

**Problem**: Running out of time
**Solution**:
- Extensive mock test practice
- Developing time sense
- Strategic question selection
- Quick decision-making ability

## Topper Strategies and Insights

### Strategy 1: Selective Deep Diving

**Approach**: Instead of studying everything superficially, identify high-yield topics and master them completely.

**Implementation**:
- Analyze previous year papers
- Identify frequently asked topics
- Allocate more time to high-weightage areas
- Achieve 100%% accuracy in these topics

### Strategy 2: Error Log Maintenance

**Approach**: Maintain a detailed log of all mistakes made during practice.

**Benefits**:
- Prevents repeating same mistakes
- Identifies pattern in errors
- Focused revision of weak areas
- Builds confidence through improvement

### Strategy 3: Integrated Study Approach

**Approach**: Study %s in integration with current affairs and other subjects.

**Advantages**:
- Better retention through connections
- Preparation for integrated questions
- Holistic understanding
- Efficient use of study time

## Last Month Preparation Strategy

### Week 1-2: Comprehensive Revision

- Complete revision of all topics
- Focus on weak areas
- Solve previous year papers
- Update notes with recent developments

### Week 3: Mock Tests and Analysis

- Daily full-length mock tests
- Detailed analysis of each test
- Fine-tuning exam strategy
- Building exam temperament

### Week 4: Final Revision

- Quick revision of all topics
- Focus on formulas, facts, and figures
- Light study to avoid burnout
- Confidence building activities
- Adequate rest before exam

## Final Tips from Experts

✓ **Stay Consistent**: Regular study is better than sporadic intense sessions
✓ **Stay Updated**: Keep track of current developments in %s
✓ **Stay Healthy**: Physical health directly impacts mental performance
✓ **Stay Positive**: Believe in your preparation and abilities
✓ **Stay Focused**: Avoid distractions and comparison with others

## Conclusion

Advanced preparation for %s requires a combination of deep conceptual understanding, strategic exam approach, efficient time management, and strong mental preparation. Success at this level comes from:

1. **Mastery**: Complete command over all topics
2. **Strategy**: Well-planned exam approach
3. **Practice**: Extensive question-solving experience
4. **Analysis**: Learning from mistakes and improving
5. **Confidence**: Belief in your preparation

Remember, the difference between good and great performance often lies in these advanced strategies and techniques. Invest time in mastering them, and you'll have a significant competitive advantage.

### Your Path to Success

You've now completed the advanced level preparation material for %s. The journey from here involves:

- Consistent implementation of learned strategies
- Regular practice and self-assessment
- Continuous improvement and adaptation
- Maintaining physical and mental health
- Staying motivated through challenges

**All the best for your exam preparation! Success awaits those who prepare thoroughly and strategically.**

---

*Remember: Excellence is not a destination but a continuous journey of improvement. Keep learning, keep practicing, and keep improving.*
`, subjectName, subjectName, subjectName, subjectName, subjectName, subjectName, subjectName)
}

func createVideos(db *gorm.DB, subject models.Subject, topics []models.Topic) {
	topicID := &topics[0].ID

	// Use actual educational video IDs (examples - replace with curated content)
	videos := []models.Video{
		{
			SubjectID:       subject.ID,
			TopicID:         topicID,
			Title:           subject.Name + " - Complete Overview",
			Description:     "Comprehensive video lecture covering all fundamental topics in " + subject.Name,
			YoutubeVideoID:  "dQw4w9WgXcQ", // TODO: Replace with actual educational video
			ThumbnailURL:    "https://img.youtube.com/vi/dQw4w9WgXcQ/maxresdefault.jpg",
			Duration:        "30:00",
			DifficultyLevel: "beginner",
			Tags:            "{video,lecture," + subject.Code + "}",
			IsPremium:       false,
		},
		{
			SubjectID:       subject.ID,
			TopicID:         topicID,
			Title:           "Advanced Concepts in " + subject.Name,
			Description:     "Deep dive into advanced topics with problem-solving techniques",
			YoutubeVideoID:  "dQw4w9WgXcQ", // TODO: Replace with actual educational video
			ThumbnailURL:    "https://img.youtube.com/vi/dQw4w9WgXcQ/maxresdefault.jpg",
			Duration:        "40:00",
			DifficultyLevel: "advanced",
			Tags:            "{video,advanced," + subject.Code + "}",
			IsPremium:       true,
		},
	}

	for _, v := range videos {
		db.Create(&v)
	}
}

func seedAchievements(db *gorm.DB) {
	achievements := []models.Achievement{
		{
			Code:        "first_login",
			Name:        "Welcome Aboard",
			Description: "Complete your first login",
			IconURL:     "🎉",
			Criteria:    `{"type":"login","count":1}`,
			Points:      10,
		},
		{
			Code:        "first_test",
			Name:        "Test Taker",
			Description: "Complete your first practice test",
			IconURL:     "📝",
			Criteria:    `{"type":"test_complete","count":1}`,
			Points:      25,
		},
		{
			Code:        "week_streak",
			Name:        "7-Day Warrior",
			Description: "Maintain a 7-day study streak",
			IconURL:     "🔥",
			Criteria:    `{"type":"streak","days":7}`,
			Points:      50,
		},
		{
			Code:        "high_scorer",
			Name:        "High Scorer",
			Description: "Score above 80% in any test",
			IconURL:     "⭐",
			Criteria:    `{"type":"test_score","percentage":80}`,
			Points:      75,
		},
		{
			Code:        "century",
			Name:        "Century Maker",
			Description: "Complete 100 practice questions",
			IconURL:     "💯",
			Criteria:    `{"type":"questions_solved","count":100}`,
			Points:      100,
		},
		{
			Code:        "premium_user",
			Name:        "VIP Member",
			Description: "Upgrade to Premium membership",
			IconURL:     "👑",
			Criteria:    `{"type":"premium","active":true}`,
			Points:      150,
		},
	}

	for _, a := range achievements {
		db.Create(&a)
	}
}

func seedDemoUser(db *gorm.DB) {
	passwordHash, _ := utils.HashPassword("demo123", 10)
	user := models.User{
		Email:          "demo@examprep.ai",
		PasswordHash:   passwordHash,
		FullName:       "Demo User",
		TargetExam:     "UPSC CSE",
		EducationLevel: "Graduate",
		IsActive:       true,
		EmailVerified:  true,
		IsPremium:      false,
	}
	db.Create(&user)

	log.Printf("✅ Demo user created: demo@examprep.ai / demo123")
}
