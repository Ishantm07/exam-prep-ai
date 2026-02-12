# ExamPrep AI - Database Architecture

## 📊 Overview

This document describes the PostgreSQL database architecture for ExamPrep AI. The schema is designed to be **scalable**, **normalized**, and **performant** while supporting all current and planned features.

---

## 🗂️ Database Structure

### Total Tables: **35+**
- **Core**: 4 tables (Users, Sessions, Tokens)
- **Exam System**: 10 tables (Categories, Subjects, Questions, Tests)
- **Content**: 8 tables (Materials, Videos, Syllabus)
- **Interviews**: 2 tables (Sessions, Conversations)
- **Analytics**: 6 tables (Progress, Achievements, Activity)
- **Admin**: 3 tables (Admin Users, Moderation)
- **Notifications**: 1 table

---

## 📋 Table Categories

### 1️⃣ **Users & Authentication** (4 tables)

#### `users`
Core user account information
```sql
- id (UUID, PK)
- email (unique, indexed)
- password_hash (bcrypt)
- full_name
- date_of_birth
- education_level
- target_exam (indexed)
- profile_picture_url
- email_verified
- is_active
- is_premium
- created_at, updated_at, last_login_at
```

**Key Features:**
- UUID primary keys for security
- Email verification support
- Premium user flag
- Soft delete capability (is_active)

#### `user_sessions`
JWT refresh token management
```sql
- id (UUID, PK)
- user_id (FK → users)
- refresh_token
- device_info (JSONB)
- ip_address (INET)
- expires_at (indexed)
- created_at
```

**Key Features:**
- Multi-device support
- Device tracking
- IP logging for security
- Automatic expiration

#### `password_reset_tokens`
Secure password reset flow
```sql
- id (UUID, PK)
- user_id (FK → users)
- token (unique)
- expires_at
- used (boolean)
- created_at
```

#### `email_verification_tokens`
Email verification system
```sql
- id (UUID, PK)
- user_id (FK → users)
- token (unique)
- expires_at
- verified (boolean)
- created_at
```

---

### 2️⃣ **Exam Categories & Subjects** (3 tables)

#### `exam_categories`
Top-level exam types (UPSC, SSC, Banking, etc.)
```sql
- id (SERIAL, PK)
- code (unique) - 'upsc', 'ssc', 'banking'
- name
- description
- icon_url
- is_active
- display_order
- created_at, updated_at
```

**Sample Data:**
```
1. UPSC Civil Services (upsc)
2. SSC (ssc)
3. Banking (banking)
4. Railway (railway)
5. State Services (state)
6. Defense (defense)
```

#### `subjects`
Subjects within each exam category
```sql
- id (SERIAL, PK)
- exam_category_id (FK → exam_categories)
- code - 'history', 'polity', 'reasoning'
- name
- description
- is_active
- display_order
- created_at, updated_at
- UNIQUE(exam_category_id, code)
```

**Sample Data:**
```
UPSC: History, Polity, Geography, Economics, Science, Essay, Current Affairs
SSC: Reasoning, Quantitative, English, General Awareness
Banking: Reasoning, Quantitative, English, Banking Awareness
```

#### `topics`
Granular topics within subjects
```sql
- id (SERIAL, PK)
- subject_id (FK → subjects)
- name
- description
- display_order
- created_at
```

**Sample Data:**
```
History → Ancient India, Medieval India, Modern India
Polity → Constitution, Parliament, Judiciary
```

---

### 3️⃣ **Questions & Tests** (5 tables)

#### `questions`
Question bank for all exams
```sql
- id (UUID, PK)
- subject_id (FK → subjects, indexed)
- topic_id (FK → topics, indexed)
- question_text (TEXT)
- question_type ('mcq', 'true_false', 'numerical')
- difficulty_level ('easy', 'medium', 'hard', indexed)
- options (JSONB) - ["Option A", "Option B", ...]
- correct_answer (INTEGER) - 0-based index
- explanation (TEXT)
- marks_positive (default 4)
- marks_negative (default -1)
- time_limit_seconds (default 60)
- is_active (indexed)
- created_by (FK → users)
- created_at, updated_at
```

**Key Features:**
- JSONB for flexible option storage
- Support for multiple question types
- Customizable marking scheme
- Soft delete (is_active)
- Creator tracking

#### `test_configurations`
Reusable test templates
```sql
- id (UUID, PK)
- name
- exam_category_id (FK → exam_categories)
- subject_id (FK → subjects)
- difficulty_level
- question_count
- time_limit_minutes
- is_mock_test
- is_public
- created_by (FK → users)
- created_at
```

#### `test_attempts`
User test sessions
```sql
- id (UUID, PK)
- user_id (FK → users, indexed)
- test_configuration_id (FK → test_configurations)
- exam_category_id (FK → exam_categories, indexed)
- subject_id (FK → subjects)
- difficulty_level
- total_questions
- attempted_questions
- correct_answers
- wrong_answers
- unanswered
- total_marks (DECIMAL)
- percentage (DECIMAL)
- time_taken_seconds
- time_limit_seconds
- started_at (indexed)
- completed_at
- status ('in_progress', 'completed', 'abandoned', indexed)
```

**Key Features:**
- Comprehensive performance metrics
- Status tracking
- Time tracking
- Link to test configuration

#### `test_responses`
Individual question answers
```sql
- id (UUID, PK)
- test_attempt_id (FK → test_attempts, indexed)
- question_id (FK → questions, indexed)
- user_answer (INTEGER, nullable)
- is_correct (BOOLEAN)
- marks_obtained (DECIMAL)
- time_taken_seconds
- marked_for_review
- answered_at
```

**Key Features:**
- Granular response tracking
- Review marking
- Time per question
- Detailed analytics support

---

### 4️⃣ **Study Materials** (2 tables)

#### `study_materials`
Study notes and materials library
```sql
- id (UUID, PK)
- subject_id (FK → subjects, indexed)
- topic_id (FK → topics)
- title
- description
- difficulty_level ('beginner', 'intermediate', 'advanced', indexed)
- content (TEXT) - Markdown format
- estimated_time_minutes
- tags (TEXT[], GIN indexed)
- view_count
- is_premium
- is_active (indexed)
- created_by (FK → users)
- created_at, updated_at
```

**Key Features:**
- Markdown content support
- Tag-based search (GIN index)
- Premium content flag
- View tracking
- Estimated reading time

#### `user_material_progress`
Track user reading progress
```sql
- id (UUID, PK)
- user_id (FK → users)
- material_id (FK → study_materials)
- progress_percentage
- is_completed
- bookmarked
- last_read_at
- completed_at
- created_at
- UNIQUE(user_id, material_id)
```

---

### 5️⃣ **Video Library** (2 tables)

#### `videos`
YouTube video library
```sql
- id (UUID, PK)
- subject_id (FK → subjects, indexed)
- topic_id (FK → topics)
- title
- description
- youtube_video_id (indexed)
- thumbnail_url
- duration_seconds
- difficulty_level
- tags (TEXT[], GIN indexed)
- view_count
- is_premium
- is_active
- created_by (FK → users)
- created_at, updated_at
```

#### `user_video_history`
Watch history and bookmarks
```sql
- id (UUID, PK)
- user_id (FK → users)
- video_id (FK → videos)
- watch_duration_seconds
- completed
- bookmarked
- last_watched_at
- created_at
```

---

### 6️⃣ **Syllabus** (2 tables)

#### `syllabus_documents`
Syllabus library (30+ years)
```sql
- id (UUID, PK)
- exam_category_id (FK → exam_categories)
- subject_id (FK → subjects)
- year
- title
- description
- content (TEXT) - Markdown
- pdf_url
- is_active
- created_at, updated_at
```

#### `user_syllabus_bookmarks`
User bookmarks and notes
```sql
- id (UUID, PK)
- user_id (FK → users)
- syllabus_document_id (FK → syllabus_documents)
- notes (TEXT)
- created_at
- UNIQUE(user_id, syllabus_document_id)
```

---

### 7️⃣ **AI Mock Interviews** (2 tables)

#### `interview_sessions`
Interview session records
```sql
- id (UUID, PK)
- user_id (FK → users, indexed)
- interview_type ('personal', 'academic', 'current_affairs', 'technical', 'mixed')
- duration_minutes
- total_questions
- average_quality_score (DECIMAL 0.00-1.00)
- performance_rating ('excellent', 'good', 'average', 'needs_improvement')
- insights (JSONB) - AI-generated insights
- started_at
- completed_at
- status ('in_progress', 'completed', 'abandoned', indexed)
```

#### `interview_conversations`
Full conversation transcript
```sql
- id (UUID, PK)
- interview_session_id (FK → interview_sessions)
- message_type ('ai_question', 'user_response', 'ai_feedback')
- message_text (TEXT)
- quality_score (DECIMAL)
- evaluation (JSONB) - Detailed evaluation
- created_at
- sequence_number
```

**Key Features:**
- Complete conversation history
- Quality scoring per response
- JSONB for flexible evaluation data
- Ordered by sequence number

---

### 8️⃣ **Progress & Analytics** (6 tables)

#### `user_study_streaks`
Daily activity tracking
```sql
- id (UUID, PK)
- user_id (FK → users, unique)
- current_streak
- longest_streak
- last_activity_date
- created_at, updated_at
```

#### `achievements`
Achievement definitions
```sql
- id (SERIAL, PK)
- code (unique) - 'first_test', 'streak_7', 'perfect_score'
- name
- description
- icon_url
- criteria (JSONB) - Unlock conditions
- points
- created_at
```

**Sample Achievements:**
```
- First Test: Complete your first test
- Week Warrior: 7-day study streak
- Perfect Score: Score 100% in any test
- Century: Complete 100 tests
- Interview Pro: Complete 10 interviews
```

#### `user_achievements`
User earned achievements
```sql
- id (UUID, PK)
- user_id (FK → users)
- achievement_id (FK → achievements)
- earned_at
- UNIQUE(user_id, achievement_id)
```

#### `user_activity_log`
Comprehensive activity tracking
```sql
- id (UUID, PK)
- user_id (FK → users, indexed)
- activity_type (indexed) - 'test_completed', 'material_read', 'video_watched', 'interview_completed'
- activity_data (JSONB)
- created_at (indexed)
```

**Key Features:**
- JSONB for flexible activity data
- Indexed for fast queries
- Supports all activity types

#### `user_subject_performance`
Subject-wise analytics
```sql
- id (UUID, PK)
- user_id (FK → users)
- subject_id (FK → subjects)
- total_tests
- average_score (DECIMAL)
- highest_score (DECIMAL)
- total_questions_attempted
- correct_answers
- accuracy_percentage (DECIMAL)
- last_test_date
- updated_at
- UNIQUE(user_id, subject_id)
```

---

### 9️⃣ **Notifications** (1 table)

#### `notifications`
User notifications
```sql
- id (UUID, PK)
- user_id (FK → users, indexed)
- title
- message (TEXT)
- notification_type ('achievement', 'reminder', 'update', 'announcement')
- is_read (indexed)
- action_url
- created_at
```

---

### 🔟 **Admin & Content Management** (2 tables)

#### `admin_users`
Admin role management
```sql
- id (UUID, PK)
- user_id (FK → users, unique)
- role ('super_admin', 'content_manager', 'moderator')
- permissions (JSONB)
- created_at
```

#### `content_moderation_queue`
Content review workflow
```sql
- id (UUID, PK)
- content_type ('question', 'material', 'video')
- content_id (UUID)
- submitted_by (FK → users)
- status ('pending', 'approved', 'rejected')
- reviewed_by (FK → admin_users)
- review_notes (TEXT)
- submitted_at
- reviewed_at
```

---

## 🚀 Performance Optimizations

### Indexes Created

#### User & Auth
- `idx_users_email` - Fast login lookups
- `idx_users_target_exam` - Filter by exam type
- `idx_user_sessions_expires_at` - Cleanup expired sessions

#### Questions & Tests
- `idx_questions_subject_id` - Filter by subject
- `idx_questions_difficulty` - Filter by difficulty
- `idx_test_attempts_user_id` - User test history
- `idx_test_attempts_status` - Active tests
- `idx_test_responses_attempt_id` - Question responses

#### Content
- `idx_study_materials_tags` (GIN) - Full-text tag search
- `idx_videos_youtube_id` - Video lookup
- `idx_videos_tags` (GIN) - Tag search

#### Analytics
- `idx_activity_log_user_id` - User activity
- `idx_activity_log_created_at` - Time-based queries

### Views for Common Queries

#### `user_dashboard_summary`
Pre-aggregated dashboard data:
- Total tests, average score
- Materials read, videos watched
- Interviews completed
- Current streak

#### `subject_performance_detail`
Subject-wise performance with exam category names

---

## 🔐 Security Features

### 1. **Password Security**
- Passwords stored as bcrypt hashes
- Never stored in plain text
- `pgcrypto` extension enabled

### 2. **Token Management**
- Separate tables for reset/verification tokens
- Expiration timestamps
- One-time use flags

### 3. **Session Security**
- JWT refresh tokens
- Device tracking
- IP logging
- Automatic expiration

### 4. **Data Integrity**
- Foreign key constraints
- Unique constraints
- NOT NULL constraints
- Check constraints (can be added)

### 5. **Soft Deletes**
- `is_active` flags instead of hard deletes
- Data retention for analytics
- Recovery capability

---

## 📈 Scalability Considerations

### 1. **UUID Primary Keys**
- Distributed system friendly
- No collision risk
- Security (non-sequential)

### 2. **JSONB Fields**
- Flexible schema evolution
- No migrations for new fields
- Indexed for performance

### 3. **Partitioning Ready**
Tables that can be partitioned:
- `test_attempts` - by created_at (monthly)
- `user_activity_log` - by created_at (monthly)
- `interview_conversations` - by created_at

### 4. **Read Replicas**
Views and indexes support read-heavy workload distribution

### 5. **Caching Strategy**
Tables suitable for Redis caching:
- `exam_categories` (rarely changes)
- `subjects` (rarely changes)
- `achievements` (static)
- `user_dashboard_summary` (5-minute cache)

---

## 🔄 Data Migration Strategy

### From localStorage to PostgreSQL

#### Phase 1: User Data
```javascript
// Migrate users
localStorage.getItem('examPrep_users') → users table
localStorage.getItem('examPrep_currentUser') → user_sessions table
localStorage.getItem('userProfile') → users table (merge)
```

#### Phase 2: Test Data
```javascript
// Migrate test history
localStorage.getItem('testHistory') → test_attempts + test_responses
```

#### Phase 3: Progress Data
```javascript
// Migrate progress
localStorage.getItem('progressStats') → user_subject_performance
localStorage.getItem('studyStreak') → user_study_streaks
```

#### Phase 4: Bookmarks & History
```javascript
// Migrate bookmarks
localStorage.getItem('videoBookmarks') → user_video_history
localStorage.getItem('watchHistory') → user_video_history
localStorage.getItem('syllabusBookmarks') → user_syllabus_bookmarks
```

---

## 🛠️ Database Setup

### Prerequisites
```bash
PostgreSQL 14+
Extensions: uuid-ossp, pgcrypto
```

### Installation
```bash
# Create database
createdb examprep_ai

# Run schema
psql -d examprep_ai -f database/schema.sql

# Run seed data (to be created)
psql -d examprep_ai -f database/seeds.sql
```

### Environment Variables
```env
DATABASE_URL=postgresql://user:password@localhost:5432/examprep_ai
DATABASE_POOL_MIN=2
DATABASE_POOL_MAX=10
```

---

## 📊 Estimated Storage

### Initial Data (Empty Platform)
- Schema: ~50 KB
- Indexes: ~100 KB
- **Total: ~150 KB**

### With Sample Data
- 500 Questions: ~500 KB
- 100 Study Materials: ~2 MB
- 100 Videos: ~50 KB
- Syllabus (30 years): ~5 MB
- **Total: ~8 MB**

### Per 1000 Users (Active)
- Users: ~500 KB
- Test Attempts: ~5 MB
- Test Responses: ~20 MB
- Activity Logs: ~10 MB
- **Total: ~35 MB per 1000 users**

### Projected for 100K Users
- **~3.5 GB** (without partitioning)
- **~2 GB** (with partitioning and archival)

---

## 🎯 Next Steps

1. **Create Seed Data** (`database/seeds.sql`)
   - Sample exam categories
   - Sample subjects
   - Sample questions
   - Sample achievements

2. **Create Migrations** (using tools like Flyway or Liquibase)
   - Version control for schema changes
   - Rollback capability

3. **Setup Connection Pool** (PgBouncer)
   - Handle concurrent connections
   - Reduce connection overhead

4. **Implement Backup Strategy**
   - Daily full backups
   - Hourly incremental backups
   - Point-in-time recovery

5. **Monitoring & Alerts**
   - Query performance monitoring
   - Slow query logs
   - Connection pool metrics
   - Disk usage alerts

---

## 📝 Notes

- All timestamps use `TIMESTAMP WITH TIME ZONE` for timezone safety
- JSONB used for flexible, evolving data structures
- GIN indexes on array fields for fast searches
- Triggers auto-update `updated_at` fields
- Views simplify complex queries
- Foreign keys ensure referential integrity
- Indexes optimized for common query patterns

---

**Database Version:** 1.0  
**Last Updated:** 2026-01-11  
**PostgreSQL Version:** 14+
