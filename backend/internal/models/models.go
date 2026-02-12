package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Base contains common fields for all models
type Base struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// User represents a user account
type User struct {
	Base
	Email             string     `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash      string     `gorm:"not null" json:"-"`
	FullName          string     `gorm:"not null" json:"full_name"`
	DateOfBirth       *time.Time `json:"date_of_birth,omitempty"`
	EducationLevel    string     `json:"education_level,omitempty"`
	TargetExam        string     `json:"target_exam,omitempty"`
	ProfilePictureURL string     `json:"profile_picture_url,omitempty"`
	EmailVerified     bool       `gorm:"default:false" json:"email_verified"`
	IsActive          bool       `gorm:"default:true" json:"is_active"`
	IsPremium         bool       `gorm:"default:false" json:"is_premium"`
	LastLoginAt       *time.Time `json:"last_login_at,omitempty"`
}

// UserSession represents a user session with refresh token
type UserSession struct {
	Base
	UserID       uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	User         User      `gorm:"foreignKey:UserID" json:"-"`
	RefreshToken string    `gorm:"not null" json:"-"`
	DeviceInfo   string    `gorm:"type:jsonb" json:"device_info,omitempty"`
	IPAddress    string    `json:"ip_address,omitempty"`
	ExpiresAt    time.Time `gorm:"not null;index" json:"expires_at"`
}

// ExamCategory represents an exam category (UPSC, SSC, etc.)
type ExamCategory struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Code         string    `gorm:"uniqueIndex;not null" json:"code"`
	Name         string    `gorm:"not null" json:"name"`
	Description  string    `json:"description,omitempty"`
	IconURL      string    `json:"icon_url,omitempty"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	DisplayOrder int       `gorm:"default:0" json:"display_order"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	Subjects     []Subject `gorm:"foreignKey:ExamCategoryID" json:"subjects,omitempty"`
}

// Subject represents a subject within an exam category
type Subject struct {
	ID             uint         `gorm:"primaryKey" json:"id"`
	ExamCategoryID uint         `gorm:"not null;index" json:"exam_category_id"`
	ExamCategory   ExamCategory `gorm:"foreignKey:ExamCategoryID" json:"exam_category,omitempty"`
	Code           string       `gorm:"not null" json:"code"`
	Name           string       `gorm:"not null" json:"name"`
	Description    string       `json:"description,omitempty"`
	IsActive       bool         `gorm:"default:true" json:"is_active"`
	DisplayOrder   int          `gorm:"default:0" json:"display_order"`
	CreatedAt      time.Time    `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time    `gorm:"autoUpdateTime" json:"updated_at"`
	Topics         []Topic      `gorm:"foreignKey:SubjectID" json:"topics,omitempty"`
}

// Topic represents a topic within a subject
type Topic struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	SubjectID    uint      `gorm:"not null;index" json:"subject_id"`
	Subject      Subject   `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	Name         string    `gorm:"not null" json:"name"`
	Description  string    `json:"description,omitempty"`
	DisplayOrder int       `gorm:"default:0" json:"display_order"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// Question represents a question in the question bank
type Question struct {
	Base
	SubjectID        uint       `gorm:"not null;index" json:"subject_id"`
	Subject          Subject    `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	TopicID          *uint      `gorm:"index" json:"topic_id,omitempty"`
	Topic            *Topic     `gorm:"foreignKey:TopicID" json:"topic,omitempty"`
	QuestionText     string     `gorm:"type:text;not null" json:"question_text"`
	QuestionType     string     `gorm:"default:'mcq'" json:"question_type"`
	DifficultyLevel  string     `gorm:"not null;index" json:"difficulty_level"`
	Options          string     `gorm:"type:jsonb;not null" json:"options"`
	CorrectAnswer    int        `gorm:"not null" json:"correct_answer"`
	Explanation      string     `gorm:"type:text" json:"explanation,omitempty"`
	MarksPositive    int        `gorm:"default:4" json:"marks_positive"`
	MarksNegative    int        `gorm:"default:-1" json:"marks_negative"`
	TimeLimitSeconds int        `gorm:"default:60" json:"time_limit_seconds"`
	IsPremium        bool       `gorm:"default:false;index" json:"is_premium"`
	IsActive         bool       `gorm:"default:true;index" json:"is_active"`
	CreatedBy        *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
}

// TestAttempt represents a user's test attempt
type TestAttempt struct {
	Base
	UserID             uuid.UUID    `gorm:"type:uuid;not null;index" json:"user_id"`
	User               User         `gorm:"foreignKey:UserID" json:"user,omitempty"`
	ExamCategoryID     uint         `gorm:"not null;index" json:"exam_category_id"`
	ExamCategory       ExamCategory `gorm:"foreignKey:ExamCategoryID" json:"exam_category,omitempty"`
	SubjectID          *uint        `json:"subject_id,omitempty"`
	Subject            *Subject     `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	DifficultyLevel    string       `json:"difficulty_level,omitempty"`
	TotalQuestions     int          `gorm:"not null" json:"total_questions"`
	AttemptedQuestions int          `gorm:"default:0" json:"attempted_questions"`
	CorrectAnswers     int          `gorm:"default:0" json:"correct_answers"`
	WrongAnswers       int          `gorm:"default:0" json:"wrong_answers"`
	Unanswered         int          `gorm:"default:0" json:"unanswered"`
	TotalMarks         float64      `gorm:"default:0" json:"total_marks"`
	Percentage         float64      `gorm:"default:0" json:"percentage"`
	TimeTakenSeconds   int          `json:"time_taken_seconds,omitempty"`
	TimeLimitSeconds   int          `json:"time_limit_seconds,omitempty"`
	StartedAt          time.Time    `gorm:"default:CURRENT_TIMESTAMP;index" json:"started_at"`
	CompletedAt        *time.Time   `json:"completed_at,omitempty"`
	Status             string       `gorm:"default:'in_progress';index" json:"status"`
}

// TestResponse represents a user's response to a question
type TestResponse struct {
	Base
	TestAttemptID    uuid.UUID   `gorm:"type:uuid;not null;index" json:"test_attempt_id"`
	TestAttempt      TestAttempt `gorm:"foreignKey:TestAttemptID" json:"-"`
	QuestionID       uuid.UUID   `gorm:"type:uuid;not null;index" json:"question_id"`
	Question         Question    `gorm:"foreignKey:QuestionID" json:"question,omitempty"`
	UserAnswer       *int        `json:"user_answer,omitempty"`
	IsCorrect        bool        `json:"is_correct"`
	MarksObtained    float64     `gorm:"default:0" json:"marks_obtained"`
	TimeTakenSeconds int         `json:"time_taken_seconds,omitempty"`
	MarkedForReview  bool        `gorm:"default:false" json:"marked_for_review"`
	AnsweredAt       *time.Time  `json:"answered_at,omitempty"`
}

// StudyMaterial represents study materials
type StudyMaterial struct {
	Base
	SubjectID       uint       `gorm:"not null;index" json:"subject_id"`
	Subject         Subject    `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	TopicID         *uint      `json:"topic_id,omitempty"`
	Topic           *Topic     `gorm:"foreignKey:TopicID" json:"topic,omitempty"`
	Title           string     `gorm:"not null" json:"title"`
	Description     string     `gorm:"type:text" json:"description,omitempty"`
	DifficultyLevel string     `gorm:"not null;index" json:"difficulty_level"`
	Content         string     `gorm:"type:text;not null" json:"content"`
	EstimatedTime   string     `json:"estimated_time,omitempty"` // Changed to string to match Seeder
	Tags            string     `gorm:"type:text[]" json:"tags,omitempty"`
	ViewCount       int        `gorm:"default:0" json:"view_count"`
	IsPremium       bool       `gorm:"default:false" json:"is_premium"`
	IsActive        bool       `gorm:"default:true;index" json:"is_active"`
	CreatedBy       *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
}

// SyllabusDocument represents syllabus files
type SyllabusDocument struct {
	Base
	ExamCategoryID uint         `gorm:"not null;index" json:"exam_category_id"`
	ExamCategory   ExamCategory `gorm:"foreignKey:ExamCategoryID" json:"exam_category,omitempty"`
	SubjectID      *uint        `json:"subject_id,omitempty"`
	Subject        *Subject     `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	Year           string       `gorm:"not null;index" json:"year"` // e.g., "2024", "2023"
	Title          string       `gorm:"not null" json:"title"`
	Description    string       `json:"description,omitempty"`
	DocumentURL    string       `gorm:"not null" json:"document_url"`
	FileType       string       `gorm:"default:'pdf'" json:"file_type"`
	FileSize       int64        `json:"file_size,omitempty"`
	IsActive       bool         `gorm:"default:true" json:"is_active"`
}

// Video represents educational videos
type Video struct {
	Base
	SubjectID       uint       `gorm:"not null;index" json:"subject_id"`
	Subject         Subject    `gorm:"foreignKey:SubjectID" json:"subject,omitempty"`
	TopicID         *uint      `json:"topic_id,omitempty"`
	Topic           *Topic     `gorm:"foreignKey:TopicID" json:"topic,omitempty"`
	Title           string     `gorm:"not null" json:"title"`
	Description     string     `gorm:"type:text" json:"description,omitempty"`
	YoutubeVideoID  string     `gorm:"not null;index" json:"youtube_video_id"`
	ThumbnailURL    string     `json:"thumbnail_url,omitempty"`
	Duration        string     `json:"duration,omitempty"` // Changed to string match Seeder
	DifficultyLevel string     `json:"difficulty_level,omitempty"`
	Tags            string     `gorm:"type:text[]" json:"tags,omitempty"`
	ViewCount       int        `gorm:"default:0" json:"view_count"`
	IsPremium       bool       `gorm:"default:false" json:"is_premium"`
	IsActive        bool       `gorm:"default:true" json:"is_active"`
	CreatedBy       *uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
}

// Achievement represents user achievements
type Achievement struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"`
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description,omitempty"`
	IconURL     string    `json:"icon_url,omitempty"`
	Criteria    string    `gorm:"type:jsonb;not null" json:"criteria"`
	Points      int       `gorm:"default:0" json:"points"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// UserAchievement represents achievements earned by users
type UserAchievement struct {
	Base
	UserID        uuid.UUID   `gorm:"type:uuid;not null" json:"user_id"`
	User          User        `gorm:"foreignKey:UserID" json:"-"`
	AchievementID uint        `gorm:"not null" json:"achievement_id"`
	Achievement   Achievement `gorm:"foreignKey:AchievementID" json:"achievement,omitempty"`
	EarnedAt      time.Time   `gorm:"default:CURRENT_TIMESTAMP" json:"earned_at"`
}

// UserStudyStreak represents user study streaks
type UserStudyStreak struct {
	Base
	UserID           uuid.UUID  `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	User             User       `gorm:"foreignKey:UserID" json:"-"`
	CurrentStreak    int        `gorm:"default:0" json:"current_streak"`
	LongestStreak    int        `gorm:"default:0" json:"longest_streak"`
	LastActivityDate *time.Time `json:"last_activity_date,omitempty"`
}

// UserMaterialProgress tracks user progress on study materials
type UserMaterialProgress struct {
	Base
	UserID          uuid.UUID     `gorm:"type:uuid;not null;index" json:"user_id"`
	User            User          `gorm:"foreignKey:UserID" json:"-"`
	StudyMaterialID uuid.UUID     `gorm:"type:uuid;not null;index" json:"study_material_id"`
	StudyMaterial   StudyMaterial `gorm:"foreignKey:StudyMaterialID" json:"study_material,omitempty"`
	IsCompleted     bool          `gorm:"default:false" json:"is_completed"`
	IsBookmarked    bool          `gorm:"default:false" json:"is_bookmarked"`
	LastViewedAt    time.Time     `gorm:"default:CURRENT_TIMESTAMP" json:"last_viewed_at"`
}

// UserVideoHistory tracks user video watch history
type UserVideoHistory struct {
	Base
	UserID         uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	User           User      `gorm:"foreignKey:UserID" json:"-"`
	VideoID        uuid.UUID `gorm:"type:uuid;not null;index" json:"video_id"`
	Video          Video     `gorm:"foreignKey:VideoID" json:"video,omitempty"`
	WatchedSeconds int       `gorm:"default:0" json:"watched_seconds"`
	IsCompleted    bool      `gorm:"default:false" json:"is_completed"`
	IsBookmarked   bool      `gorm:"default:false" json:"is_bookmarked"`
	LastWatchedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"last_watched_at"`
}

// TableName methods for custom table names (if needed)
func (User) TableName() string {
	return "users"
}

func (UserSession) TableName() string {
	return "user_sessions"
}

func (ExamCategory) TableName() string {
	return "exam_categories"
}

func (Subject) TableName() string {
	return "subjects"
}

func (Topic) TableName() string {
	return "topics"
}

func (Question) TableName() string {
	return "questions"
}

func (TestAttempt) TableName() string {
	return "test_attempts"
}

func (TestResponse) TableName() string {
	return "test_responses"
}

func (StudyMaterial) TableName() string {
	return "study_materials"
}

func (Video) TableName() string {
	return "videos"
}

func (SyllabusDocument) TableName() string {
	return "syllabus_documents"
}

func (Achievement) TableName() string {
	return "achievements"
}

func (UserAchievement) TableName() string {
	return "user_achievements"
}

func (UserStudyStreak) TableName() string {
	return "user_study_streaks"
}

func (UserMaterialProgress) TableName() string {
	return "user_material_progress"
}

func (UserVideoHistory) TableName() string {
	return "user_video_history"
}
