# Database Quick Reference Guide

## 📋 Table of Contents
1. [Setup Commands](#setup-commands)
2. [Common Queries](#common-queries)
3. [Data Migration](#data-migration)
4. [Backup & Restore](#backup--restore)
5. [Useful SQL Snippets](#useful-sql-snippets)

---

## 🚀 Setup Commands

### Initial Setup (After PostgreSQL Installation)

```powershell
# 1. Create database
psql -U postgres -c "CREATE DATABASE examprep_ai;"

# 2. Run schema
psql -U postgres -d examprep_ai -f database/schema.sql

# 3. Run seed data
psql -U postgres -d examprep_ai -f database/seeds.sql

# 4. Verify installation
psql -U postgres -d examprep_ai -c "\dt"
```

### Connect to Database

```powershell
# Interactive mode
psql -U postgres -d examprep_ai

# Run single command
psql -U postgres -d examprep_ai -c "SELECT COUNT(*) FROM users;"

# Run SQL file
psql -U postgres -d examprep_ai -f your_script.sql
```

---

## 📊 Common Queries

### Check Seed Data

```sql
-- Count all tables
SELECT 
    schemaname,
    tablename,
    (SELECT COUNT(*) FROM pg_catalog.pg_class WHERE relname = tablename) as row_count
FROM pg_tables
WHERE schemaname = 'public'
ORDER BY tablename;

-- Quick summary
SELECT 'Exam Categories' as table_name, COUNT(*) as count FROM exam_categories
UNION ALL
SELECT 'Subjects', COUNT(*) FROM subjects
UNION ALL
SELECT 'Questions', COUNT(*) FROM questions
UNION ALL
SELECT 'Study Materials', COUNT(*) FROM study_materials
UNION ALL
SELECT 'Videos', COUNT(*) FROM videos
UNION ALL
SELECT 'Achievements', COUNT(*) FROM achievements
UNION ALL
SELECT 'Users', COUNT(*) FROM users;
```

### View Exam Structure

```sql
-- All exams with subject count
SELECT 
    ec.name as exam_name,
    COUNT(s.id) as subject_count
FROM exam_categories ec
LEFT JOIN subjects s ON ec.id = s.exam_category_id
GROUP BY ec.id, ec.name
ORDER BY ec.display_order;

-- Questions per subject
SELECT 
    ec.name as exam,
    s.name as subject,
    COUNT(q.id) as question_count
FROM exam_categories ec
JOIN subjects s ON ec.id = s.exam_category_id
LEFT JOIN questions q ON s.id = q.subject_id
GROUP BY ec.name, s.name
ORDER BY ec.name, s.name;
```

### User Statistics

```sql
-- User dashboard (using view)
SELECT * FROM user_dashboard_summary WHERE user_id = 'USER_UUID_HERE';

-- Recent test attempts
SELECT 
    ta.id,
    ec.name as exam,
    s.name as subject,
    ta.percentage,
    ta.total_marks,
    ta.started_at,
    ta.status
FROM test_attempts ta
JOIN exam_categories ec ON ta.exam_category_id = ec.id
LEFT JOIN subjects s ON ta.subject_id = s.id
WHERE ta.user_id = 'USER_UUID_HERE'
ORDER BY ta.started_at DESC
LIMIT 10;
```

---

## 🔄 Data Migration

### Migrate from localStorage

```sql
-- Example: Migrate user from localStorage JSON
-- Input: {"email": "user@example.com", "name": "John Doe", "goal": "UPSC CSE"}

INSERT INTO users (email, password_hash, full_name, target_exam, email_verified)
VALUES (
    'user@example.com',
    crypt('temporary_password', gen_salt('bf')),
    'John Doe',
    'UPSC CSE',
    false
)
RETURNING id;

-- Migrate test history
-- Input: localStorage testHistory array
INSERT INTO test_attempts (
    user_id, 
    exam_category_id, 
    subject_id, 
    total_questions,
    correct_answers,
    wrong_answers,
    total_marks,
    percentage,
    time_taken_seconds,
    started_at,
    completed_at,
    status
)
SELECT 
    'USER_UUID'::uuid,
    ec.id,
    s.id,
    -- Map from localStorage data
    json_data->>'totalQuestions',
    json_data->>'correctAnswers',
    json_data->>'wrongAnswers',
    json_data->>'totalMarks',
    json_data->>'percentage',
    json_data->>'timeTaken',
    (json_data->>'startedAt')::timestamp,
    (json_data->>'completedAt')::timestamp,
    'completed'
FROM json_array_elements('[...]'::json) as json_data
JOIN exam_categories ec ON ec.code = json_data->>'examType'
LEFT JOIN subjects s ON s.code = json_data->>'subject';
```

### Bulk Insert Questions

```sql
-- Template for bulk question insert
INSERT INTO questions (
    subject_id,
    question_text,
    question_type,
    difficulty_level,
    options,
    correct_answer,
    explanation
)
VALUES
    (1, 'Question 1?', 'mcq', 'easy', '["A","B","C","D"]'::jsonb, 0, 'Explanation 1'),
    (1, 'Question 2?', 'mcq', 'medium', '["A","B","C","D"]'::jsonb, 1, 'Explanation 2'),
    (1, 'Question 3?', 'mcq', 'hard', '["A","B","C","D"]'::jsonb, 2, 'Explanation 3');
```

---

## 💾 Backup & Restore

### Backup Database

```powershell
# Full database backup
pg_dump -U postgres examprep_ai > backup_$(Get-Date -Format 'yyyy-MM-dd').sql

# Backup specific tables
pg_dump -U postgres -t users -t test_attempts examprep_ai > user_data_backup.sql

# Compressed backup
pg_dump -U postgres -Fc examprep_ai > backup.dump
```

### Restore Database

```powershell
# Restore from SQL file
psql -U postgres -d examprep_ai < backup.sql

# Restore from compressed dump
pg_restore -U postgres -d examprep_ai backup.dump

# Drop and recreate database before restore
psql -U postgres -c "DROP DATABASE IF EXISTS examprep_ai;"
psql -U postgres -c "CREATE DATABASE examprep_ai;"
psql -U postgres -d examprep_ai < backup.sql
```

### Scheduled Backups (Windows Task Scheduler)

```powershell
# Create backup script: backup.ps1
$date = Get-Date -Format "yyyy-MM-dd_HH-mm"
$backupPath = "C:\Backups\ExamPrep"
$backupFile = "$backupPath\examprep_$date.sql"

# Create directory if not exists
if (!(Test-Path $backupPath)) {
    New-Item -ItemType Directory -Path $backupPath
}

# Run backup
& "C:\Program Files\PostgreSQL\16\bin\pg_dump.exe" -U postgres examprep_ai > $backupFile

# Delete backups older than 30 days
Get-ChildItem $backupPath -Filter *.sql | Where-Object {
    $_.LastWriteTime -lt (Get-Date).AddDays(-30)
} | Remove-Item
```

---

## 🔧 Useful SQL Snippets

### Reset Test Data

```sql
-- Clear all test attempts (keep users and questions)
TRUNCATE TABLE test_attempts, test_responses CASCADE;

-- Reset user progress
TRUNCATE TABLE user_material_progress, user_video_history, user_study_streaks CASCADE;
```

### Add New Exam Category

```sql
-- Add new exam
INSERT INTO exam_categories (code, name, description, display_order)
VALUES ('gate', 'GATE', 'Graduate Aptitude Test in Engineering', 7);

-- Add subjects for new exam
INSERT INTO subjects (exam_category_id, code, name, description, display_order)
SELECT 
    ec.id,
    'engineering_maths',
    'Engineering Mathematics',
    'Linear Algebra, Calculus, Differential Equations',
    1
FROM exam_categories ec
WHERE ec.code = 'gate';
```

### Update User Password

```sql
-- Update password (use bcrypt hash)
UPDATE users 
SET password_hash = crypt('new_password', gen_salt('bf'))
WHERE email = 'user@example.com';
```

### Find Duplicate Questions

```sql
-- Find questions with same text
SELECT 
    question_text,
    COUNT(*) as count
FROM questions
GROUP BY question_text
HAVING COUNT(*) > 1;
```

### Performance Analysis

```sql
-- Slowest queries (requires pg_stat_statements extension)
SELECT 
    query,
    calls,
    total_time,
    mean_time,
    max_time
FROM pg_stat_statements
ORDER BY mean_time DESC
LIMIT 10;

-- Table sizes
SELECT 
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) AS size
FROM pg_tables
WHERE schemaname = 'public'
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- Index usage
SELECT 
    schemaname,
    tablename,
    indexname,
    idx_scan,
    idx_tup_read,
    idx_tup_fetch
FROM pg_stat_user_indexes
ORDER BY idx_scan DESC;
```

### Data Cleanup

```sql
-- Delete inactive users (older than 1 year, never logged in)
DELETE FROM users
WHERE is_active = false 
  AND last_login_at IS NULL
  AND created_at < NOW() - INTERVAL '1 year';

-- Archive old test attempts (move to archive table)
CREATE TABLE test_attempts_archive (LIKE test_attempts INCLUDING ALL);

INSERT INTO test_attempts_archive
SELECT * FROM test_attempts
WHERE completed_at < NOW() - INTERVAL '6 months';

DELETE FROM test_attempts
WHERE completed_at < NOW() - INTERVAL '6 months';
```

### Generate Reports

```sql
-- Daily active users
SELECT 
    DATE(last_login_at) as date,
    COUNT(DISTINCT id) as active_users
FROM users
WHERE last_login_at >= NOW() - INTERVAL '30 days'
GROUP BY DATE(last_login_at)
ORDER BY date DESC;

-- Popular subjects
SELECT 
    s.name as subject,
    COUNT(DISTINCT ta.user_id) as unique_users,
    COUNT(ta.id) as total_tests,
    AVG(ta.percentage) as avg_score
FROM test_attempts ta
JOIN subjects s ON ta.subject_id = s.id
WHERE ta.status = 'completed'
GROUP BY s.id, s.name
ORDER BY total_tests DESC;

-- User engagement
SELECT 
    CASE 
        WHEN test_count = 0 THEN 'No Tests'
        WHEN test_count BETWEEN 1 AND 5 THEN '1-5 Tests'
        WHEN test_count BETWEEN 6 AND 20 THEN '6-20 Tests'
        ELSE '20+ Tests'
    END as engagement_level,
    COUNT(*) as user_count
FROM (
    SELECT 
        u.id,
        COUNT(ta.id) as test_count
    FROM users u
    LEFT JOIN test_attempts ta ON u.id = ta.user_id
    GROUP BY u.id
) as user_tests
GROUP BY engagement_level
ORDER BY engagement_level;
```

---

## 🔍 Debugging

### Check Constraints

```sql
-- View all constraints
SELECT 
    conname as constraint_name,
    contype as constraint_type,
    conrelid::regclass as table_name
FROM pg_constraint
WHERE connamespace = 'public'::regnamespace;
```

### View Indexes

```sql
-- All indexes
SELECT 
    tablename,
    indexname,
    indexdef
FROM pg_indexes
WHERE schemaname = 'public'
ORDER BY tablename, indexname;
```

### Check Foreign Keys

```sql
-- All foreign key relationships
SELECT 
    tc.table_name,
    kcu.column_name,
    ccu.table_name AS foreign_table_name,
    ccu.column_name AS foreign_column_name
FROM information_schema.table_constraints AS tc
JOIN information_schema.key_column_usage AS kcu
    ON tc.constraint_name = kcu.constraint_name
JOIN information_schema.constraint_column_usage AS ccu
    ON ccu.constraint_name = tc.constraint_name
WHERE tc.constraint_type = 'FOREIGN KEY'
ORDER BY tc.table_name;
```

---

## 📝 Notes

- Always backup before running destructive operations
- Use transactions for batch operations
- Test queries on development database first
- Monitor query performance regularly
- Keep statistics up to date: `ANALYZE;`
- Vacuum regularly: `VACUUM ANALYZE;`

---

## 🔗 Useful psql Commands

```sql
\l              -- List all databases
\c dbname       -- Connect to database
\dt             -- List all tables
\d tablename    -- Describe table structure
\du             -- List all users/roles
\df             -- List all functions
\dv             -- List all views
\di             -- List all indexes
\x              -- Toggle expanded display
\timing         -- Toggle query timing
\q              -- Quit psql
\?              -- Help
```

---

**Last Updated:** 2026-01-11
