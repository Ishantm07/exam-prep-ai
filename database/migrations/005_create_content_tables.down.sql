-- Migration Rollback: Drop Content Tables
-- Description: Rollback migration 005 - removes all content tables
-- Version: 005
-- Created: 2026-01-24

-- Drop triggers first
DROP TRIGGER IF EXISTS update_syllabus_updated_at ON syllabus;
DROP TRIGGER IF EXISTS update_videos_updated_at ON videos;
DROP TRIGGER IF EXISTS update_materials_updated_at ON study_materials;
DROP TRIGGER IF EXISTS update_questions_updated_at ON questions;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop tables (cascade to remove dependent objects)
DROP TABLE IF EXISTS syllabus CASCADE;
DROP TABLE IF EXISTS videos CASCADE;
DROP TABLE IF EXISTS study_materials CASCADE;
DROP TABLE IF EXISTS questions CASCADE;
