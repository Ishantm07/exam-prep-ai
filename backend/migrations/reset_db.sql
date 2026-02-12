-- Database Reset and Migration Script for ExamPrep AI
-- Purpose: Clean slate for development/testing

-- Drop all tables in correct order (respecting foreign keys)
DROP TABLE IF EXISTS user_video_history CASCADE;
DROP TABLE IF EXISTS user_material_progress CASCADE;
DROP TABLE IF EXISTS user_study_streaks CASCADE;
DROP TABLE IF EXISTS user_achievements CASCADE;
DROP TABLE IF EXISTS test_responses CASCADE;
DROP TABLE IF EXISTS test_attempts CASCADE;
DROP TABLE IF EXISTS user_sessions CASCADE;
DROP TABLE IF EXISTS videos CASCADE;
DROP TABLE IF EXISTS study_materials CASCADE;
DROP TABLE IF EXISTS questions CASCADE;
DROP TABLE IF EXISTS topics CASCADE;
DROP TABLE IF EXISTS subjects CASCADE;
DROP TABLE IF EXISTS exam_categories CASCADE;
DROP TABLE IF EXISTS achievements CASCADE;
DROP TABLE IF EXISTS users CASCADE;

-- Create UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Success message
SELECT 'Database reset complete. Run AutoMigrate to create fresh schema.' AS status;
