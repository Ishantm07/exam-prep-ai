-- Migration: Create Content Tables
-- Description: Create tables for questions, study materials, videos, and syllabus
-- Version: 005
-- Created: 2026-01-24

-- =====================================================
-- Table: questions
-- Purpose: Store all exam questions with metadata
-- =====================================================
CREATE TABLE IF NOT EXISTS questions (
    id SERIAL PRIMARY KEY,
    exam_type VARCHAR(50) NOT NULL,
    subject VARCHAR(100) NOT NULL,
    question TEXT NOT NULL,
    options JSONB NOT NULL, -- Array of 4 options
    correct_index INTEGER NOT NULL CHECK (correct_index >= 0 AND correct_index <= 3),
    explanation TEXT NOT NULL,
    difficulty VARCHAR(20) NOT NULL CHECK (difficulty IN ('easy', 'medium', 'hard')),
    topics JSONB DEFAULT '[]'::jsonb, -- Array of topic strings
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE NULL -- Soft delete support
);

-- Indexes for questions table
CREATE INDEX idx_questions_exam_type ON questions(exam_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_questions_subject ON questions(subject) WHERE deleted_at IS NULL;
CREATE INDEX idx_questions_difficulty ON questions(difficulty) WHERE deleted_at IS NULL;
CREATE INDEX idx_questions_exam_subject ON questions(exam_type, subject) WHERE deleted_at IS NULL;
CREATE INDEX idx_questions_full_filter ON questions(exam_type, subject, difficulty) WHERE deleted_at IS NULL;

-- Full-text search index
CREATE INDEX idx_questions_search ON questions USING gin(to_tsvector('english', question));

-- =====================================================
-- Table: study_materials
-- Purpose: Store study materials (PDFs, documents)
-- =====================================================
CREATE TABLE IF NOT EXISTS study_materials (
    id SERIAL PRIMARY KEY,
    exam_type VARCHAR(50) NOT NULL,
    subject VARCHAR(100) NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    content TEXT NOT NULL, -- Full markdown content
    difficulty VARCHAR(20) NOT NULL CHECK (difficulty IN ('beginner', 'intermediate', 'advanced')),
    topics JSONB DEFAULT '[]'::jsonb, -- Array of topic strings
    estimated_time VARCHAR(50) DEFAULT '60 min', -- e.g., "60 min", "2 hours"
    file_url VARCHAR(500) NULL, -- Optional PDF URL
    views INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE NULL
);

-- Indexes for study_materials table
CREATE INDEX idx_materials_exam_type ON study_materials(exam_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_materials_subject ON study_materials(subject) WHERE deleted_at IS NULL;
CREATE INDEX idx_materials_difficulty ON study_materials(difficulty) WHERE deleted_at IS NULL;
CREATE INDEX idx_materials_exam_subject ON study_materials(exam_type, subject) WHERE deleted_at IS NULL;
CREATE INDEX idx_materials_full_filter ON study_materials(exam_type, subject, difficulty) WHERE deleted_at IS NULL;
CREATE INDEX idx_materials_views ON study_materials(views DESC) WHERE deleted_at IS NULL;

-- Full-text search index
CREATE INDEX idx_materials_search ON study_materials USING gin(to_tsvector('english', title || ' ' || description));

-- =====================================================
-- Table: videos
-- Purpose: Store video library (YouTube links)
-- =====================================================
CREATE TABLE IF NOT EXISTS videos (
    id SERIAL PRIMARY KEY,
    exam_type VARCHAR(50) NOT NULL,
    subject VARCHAR(100) NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    youtube_id VARCHAR(50) NOT NULL, -- YouTube video ID
    thumbnail_url VARCHAR(500) NULL,
    difficulty VARCHAR(20) NOT NULL CHECK (difficulty IN ('beginner', 'intermediate', 'advanced')),
    duration VARCHAR(20) DEFAULT '10:00', -- e.g., "15:30", "1:23:45"
    channel_name VARCHAR(255) DEFAULT 'Education Channel',
    views INTEGER DEFAULT 0,
    likes INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE NULL
);

-- Indexes for videos table
CREATE INDEX idx_videos_exam_type ON videos(exam_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_videos_subject ON videos(subject) WHERE deleted_at IS NULL;
CREATE INDEX idx_videos_difficulty ON videos(difficulty) WHERE deleted_at IS NULL;
CREATE INDEX idx_videos_exam_subject ON videos(exam_type, subject) WHERE deleted_at IS NULL;
CREATE INDEX idx_videos_full_filter ON videos(exam_type, subject, difficulty) WHERE deleted_at IS NULL;
CREATE INDEX idx_videos_views ON videos(views DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_videos_youtube_id ON videos(youtube_id) WHERE deleted_at IS NULL;

-- Full-text search index
CREATE INDEX idx_videos_search ON videos USING gin(to_tsvector('english', title || ' ' || description));

-- =====================================================
-- Table: syllabus
-- Purpose: Store exam syllabus organized by year
-- =====================================================
CREATE TABLE IF NOT EXISTS syllabus (
    id SERIAL PRIMARY KEY,
    exam_type VARCHAR(50) NOT NULL,
    year_range VARCHAR(20) NOT NULL, -- e.g., "2024", "2020-2022"
    subject VARCHAR(100) NOT NULL,
    topics JSONB NOT NULL, -- Array of topic strings
    changes TEXT NULL, -- Description of changes from previous year
    weightage INTEGER NULL, -- Percentage weightage (0-100)
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE NULL,
    UNIQUE(exam_type, year_range, subject)
);

-- Indexes for syllabus table
CREATE INDEX idx_syllabus_exam_type ON syllabus(exam_type) WHERE deleted_at IS NULL;
CREATE INDEX idx_syllabus_year ON syllabus(year_range) WHERE deleted_at IS NULL;
CREATE INDEX idx_syllabus_exam_year ON syllabus(exam_type, year_range) WHERE deleted_at IS NULL;

-- =====================================================
-- Triggers for updated_at
-- =====================================================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_questions_updated_at BEFORE UPDATE ON questions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_materials_updated_at BEFORE UPDATE ON study_materials
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_videos_updated_at BEFORE UPDATE ON videos
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_syllabus_updated_at BEFORE UPDATE ON syllabus
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- =====================================================
-- Comments for documentation
-- =====================================================
COMMENT ON TABLE questions IS 'Stores all exam questions with options and explanations';
COMMENT ON TABLE study_materials IS 'Stores study materials including PDFs and markdown content';
COMMENT ON TABLE videos IS 'Stores video library with YouTube integration';
COMMENT ON TABLE syllabus IS 'Stores exam syllabus organized by year and subject';

COMMENT ON COLUMN questions.options IS 'JSONB array of 4 option strings';
COMMENT ON COLUMN questions.correct_index IS 'Index of correct option (0-3)';
COMMENT ON COLUMN study_materials.content IS 'Full markdown formatted content';
COMMENT ON COLUMN videos.youtube_id IS 'YouTube video ID for embedding';
COMMENT ON COLUMN syllabus.topics IS 'JSONB array of topic strings covered in this subject';
