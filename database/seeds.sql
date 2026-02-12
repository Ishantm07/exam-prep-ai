-- ============================================================================
-- ExamPrep AI - Database Seed Data
-- ============================================================================
-- Version: 1.0
-- Description: Sample data for development and testing
-- ============================================================================

-- Clear existing data (optional - comment out if you want to preserve data)
-- TRUNCATE TABLE users, exam_categories, subjects, questions, study_materials, videos, syllabus_documents, achievements CASCADE;

-- ============================================================================
-- EXAM CATEGORIES
-- ============================================================================

INSERT INTO exam_categories (code, name, description, display_order) VALUES
('upsc', 'UPSC Civil Services', 'Union Public Service Commission - Civil Services Examination including IAS, IPS, IFS', 1),
('ssc', 'SSC (CGL, CHSL, MTS)', 'Staff Selection Commission - Combined Graduate Level, CHSL, MTS exams', 2),
('banking', 'Banking (IBPS, SBI, RBI)', 'Banking exams including IBPS PO/Clerk, SBI PO/Clerk, RBI Grade B', 3),
('railway', 'Railway (RRB, RPF)', 'Railway Recruitment Board - NTPC, Group D, RPF exams', 4),
('state', 'State Services', 'State Public Service Commission exams across all states', 5),
('defense', 'Defense (NDA, CDS)', 'Defense exams including NDA, CDS, AFCAT, Indian Army', 6);

-- ============================================================================
-- SUBJECTS
-- ============================================================================

-- UPSC Subjects
INSERT INTO subjects (exam_category_id, code, name, description, display_order) VALUES
(1, 'history', 'History', 'Ancient, Medieval, Modern Indian History and World History', 1),
(1, 'polity', 'Polity & Constitution', 'Indian Constitution, Political System, Governance', 2),
(1, 'geography', 'Geography', 'Physical, Indian, World Geography and Environment', 3),
(1, 'economics', 'Economics', 'Indian Economy, Economic Development, Budget & Planning', 4),
(1, 'science', 'Science & Technology', 'Physics, Chemistry, Biology, Space, Technology', 5),
(1, 'essay', 'Essay Writing', 'Essay writing on social, political, philosophical topics', 6),
(1, 'current_affairs', 'Current Affairs', 'National and International current events', 7);

-- SSC Subjects
INSERT INTO subjects (exam_category_id, code, name, description, display_order) VALUES
(2, 'reasoning', 'General Intelligence', 'Logical, Analytical, Verbal and Non-Verbal Reasoning', 1),
(2, 'quantitative', 'Quantitative Aptitude', 'Arithmetic, Algebra, Geometry, Data Interpretation', 2),
(2, 'english', 'English Language', 'Grammar, Vocabulary, Comprehension, Sentence Correction', 3),
(2, 'general_awareness', 'General Awareness', 'History, Geography, Polity, Economics, Science', 4);

-- Banking Subjects
INSERT INTO subjects (exam_category_id, code, name, description, display_order) VALUES
(3, 'reasoning', 'Reasoning Ability', 'Logical Reasoning, Puzzles, Seating Arrangement', 1),
(3, 'quantitative', 'Quantitative Aptitude', 'Number Systems, DI, Time & Work, Profit & Loss', 2),
(3, 'english', 'English Language', 'Grammar, Vocabulary, RC, Cloze Test', 3),
(3, 'banking_awareness', 'Banking Awareness', 'Banking Terms, RBI Functions, Financial Institutions', 4);

-- Railway Subjects
INSERT INTO subjects (exam_category_id, code, name, description, display_order) VALUES
(4, 'general_awareness', 'General Awareness', 'Indian Railways, Economics, Current Affairs, Sports', 1),
(4, 'reasoning', 'General Intelligence', 'Reasoning and Logical Ability', 2),
(4, 'mathematics', 'Mathematics', 'Arithmetic and Basic Mathematics', 3);

-- State Services Subjects
INSERT INTO subjects (exam_category_id, code, name, description, display_order) VALUES
(5, 'state_history', 'State History', 'History specific to the state', 1),
(5, 'state_geography', 'State Geography', 'Geography and resources of the state', 2),
(5, 'general_studies', 'General Studies', 'Indian Polity, Economy, Science', 3);

-- Defense Subjects
INSERT INTO subjects (exam_category_id, code, name, description, display_order) VALUES
(6, 'mathematics', 'Mathematics', 'Algebra, Trigonometry, Calculus, Vectors', 1),
(6, 'general_ability', 'General Ability', 'Physics, Chemistry, Biology, General Science', 2),
(6, 'defense_awareness', 'Defense Awareness', 'Indian Armed Forces, Ranks, Missiles, Exercises', 3);

-- ============================================================================
-- TOPICS
-- ============================================================================

-- UPSC History Topics
INSERT INTO topics (subject_id, name, display_order) VALUES
(1, 'Ancient India', 1),
(1, 'Medieval India', 2),
(1, 'Modern India', 3),
(1, 'World History', 4),
(1, 'Art & Culture', 5);

-- UPSC Polity Topics
INSERT INTO topics (subject_id, name, display_order) VALUES
(2, 'Constitution Basics', 1),
(2, 'Fundamental Rights', 2),
(2, 'Parliament', 3),
(2, 'Judiciary', 4),
(2, 'Local Government', 5);

-- SSC Reasoning Topics
INSERT INTO topics (subject_id, name, display_order) VALUES
(8, 'Series', 1),
(8, 'Coding-Decoding', 2),
(8, 'Analogy', 3),
(8, 'Blood Relations', 4),
(8, 'Direction Sense', 5);

-- ============================================================================
-- SAMPLE QUESTIONS
-- ============================================================================

-- UPSC History Questions
INSERT INTO questions (subject_id, topic_id, question_text, question_type, difficulty_level, options, correct_answer, explanation, marks_positive, marks_negative) VALUES
(1, 1, 'The Indus Valley Civilization was discovered in which year?', 'mcq', 'easy', 
 '["1921", "1931", "1941", "1951"]'::jsonb, 0, 
 'The Indus Valley Civilization was first discovered in 1921 when Daya Ram Sahni excavated Harappa.', 4, -1),

(1, 1, 'Which of the following was NOT a site of the Indus Valley Civilization?', 'mcq', 'medium',
 '["Harappa", "Mohenjo-Daro", "Lothal", "Pataliputra"]'::jsonb, 3,
 'Pataliputra was the capital of the Mauryan Empire, not an Indus Valley site.', 4, -1),

(1, 2, 'Who founded the Delhi Sultanate?', 'mcq', 'easy',
 '["Qutbuddin Aibak", "Alauddin Khilji", "Muhammad Bin Tughlaq", "Babur"]'::jsonb, 0,
 'Qutbuddin Aibak founded the Delhi Sultanate in 1206 AD.', 4, -1),

(1, 3, 'The Revolt of 1857 started from which place?', 'mcq', 'easy',
 '["Meerut", "Delhi", "Lucknow", "Kanpur"]'::jsonb, 0,
 'The Revolt of 1857 started from Meerut on May 10, 1857.', 4, -1),

(1, 3, 'Who was the first Viceroy of India?', 'mcq', 'medium',
 '["Lord Canning", "Lord Dalhousie", "Lord Curzon", "Lord Mountbatten"]'::jsonb, 0,
 'Lord Canning became the first Viceroy of India in 1858 after the Government of India Act.', 4, -1);

-- UPSC Polity Questions
INSERT INTO questions (subject_id, topic_id, question_text, question_type, difficulty_level, options, correct_answer, explanation, marks_positive, marks_negative) VALUES
(2, 6, 'How many Fundamental Rights are there in the Indian Constitution?', 'mcq', 'easy',
 '["5", "6", "7", "8"]'::jsonb, 1,
 'There are 6 Fundamental Rights in the Indian Constitution (Right to Property was removed by 44th Amendment).', 4, -1),

(2, 6, 'Which Article of the Constitution is called the "Heart and Soul" of the Constitution?', 'mcq', 'medium',
 '["Article 14", "Article 19", "Article 21", "Article 32"]'::jsonb, 3,
 'Dr. B.R. Ambedkar called Article 32 (Right to Constitutional Remedies) the Heart and Soul of the Constitution.', 4, -1),

(2, 7, 'The maximum strength of Lok Sabha is:', 'mcq', 'easy',
 '["500", "525", "545", "552"]'::jsonb, 3,
 'The maximum strength of Lok Sabha is 552 (530 from states + 20 from UTs + 2 Anglo-Indians).', 4, -1);

-- SSC Reasoning Questions
INSERT INTO questions (subject_id, topic_id, question_text, question_type, difficulty_level, options, correct_answer, explanation, marks_positive, marks_negative) VALUES
(8, 11, 'Find the next number in the series: 2, 6, 12, 20, ?', 'mcq', 'easy',
 '["28", "30", "32", "36"]'::jsonb, 1,
 'Pattern: +4, +6, +8, +10. So next is 20 + 10 = 30.', 2, -0.5),

(8, 12, 'If CODING is written as DPEJOH, how is BEST written?', 'mcq', 'medium',
 '["CFTU", "CETU", "BCTU", "CDTU"]'::jsonb, 0,
 'Each letter is shifted by +1. B→C, E→F, S→T, T→U = CFTU.', 2, -0.5),

(8, 13, 'Doctor : Hospital :: Teacher : ?', 'mcq', 'easy',
 '["School", "Student", "Book", "Class"]'::jsonb, 0,
 'Doctor works in Hospital, Teacher works in School.', 2, -0.5);

-- SSC Quantitative Questions
INSERT INTO questions (subject_id, topic_id, question_text, question_type, difficulty_level, options, correct_answer, explanation, marks_positive, marks_negative) VALUES
(9, NULL, 'What is 25% of 80?', 'mcq', 'easy',
 '["15", "20", "25", "30"]'::jsonb, 1,
 '25% of 80 = (25/100) × 80 = 20.', 2, -0.5),

(9, NULL, 'If a product is sold at Rs. 120 after a 20% discount, what was the marked price?', 'mcq', 'medium',
 '["Rs. 140", "Rs. 144", "Rs. 150", "Rs. 160"]'::jsonb, 2,
 'Let MP = x. After 20% discount: 0.8x = 120, so x = 150.', 2, -0.5),

(9, NULL, 'The average of 10, 20, 30, 40, 50 is:', 'mcq', 'easy',
 '["25", "30", "35", "40"]'::jsonb, 1,
 'Average = (10+20+30+40+50)/5 = 150/5 = 30.', 2, -0.5);

-- Banking Questions
INSERT INTO questions (subject_id, topic_id, question_text, question_type, difficulty_level, options, correct_answer, explanation, marks_positive, marks_negative) VALUES
(13, NULL, 'What does RBI stand for?', 'mcq', 'easy',
 '["Reserve Bank of India", "Regional Bank of India", "Retail Bank of India", "Rural Bank of India"]'::jsonb, 0,
 'RBI stands for Reserve Bank of India, the central bank of India.', 1, -0.25),

(13, NULL, 'The headquarters of RBI is located in:', 'mcq', 'easy',
 '["New Delhi", "Mumbai", "Kolkata", "Chennai"]'::jsonb, 1,
 'The headquarters of RBI is in Mumbai, Maharashtra.', 1, -0.25),

(13, NULL, 'What is the full form of NEFT?', 'mcq', 'medium',
 '["National Electronic Funds Transfer", "New Electronic Funds Transfer", "National Easy Funds Transfer", "National Electronic Finance Transfer"]'::jsonb, 0,
 'NEFT stands for National Electronic Funds Transfer.', 1, -0.25);

-- Defense Mathematics Questions
INSERT INTO questions (subject_id, topic_id, question_text, question_type, difficulty_level, options, correct_answer, explanation, marks_positive, marks_negative) VALUES
(19, NULL, 'What is the value of sin 30°?', 'mcq', 'easy',
 '["1/2", "1/√2", "√3/2", "1"]'::jsonb, 0,
 'sin 30° = 1/2 (standard trigonometric value).', 2.5, 0),

(19, NULL, 'If a² + b² = 25 and ab = 12, find a + b:', 'mcq', 'medium',
 '["5", "6", "7", "8"]'::jsonb, 2,
 '(a+b)² = a² + b² + 2ab = 25 + 24 = 49, so a+b = 7.', 2.5, 0),

(19, NULL, 'The derivative of x² is:', 'mcq', 'easy',
 '["x", "2x", "x²/2", "2"]'::jsonb, 1,
 'd/dx(x²) = 2x (power rule).', 2.5, 0);

-- ============================================================================
-- ACHIEVEMENTS
-- ============================================================================

INSERT INTO achievements (code, name, description, criteria, points) VALUES
('first_test', 'First Steps', 'Complete your first test', '{"tests_completed": 1}'::jsonb, 10),
('perfect_score', 'Perfect Score', 'Score 100% in any test', '{"perfect_scores": 1}'::jsonb, 50),
('streak_7', 'Week Warrior', 'Maintain a 7-day study streak', '{"streak_days": 7}'::jsonb, 25),
('streak_30', 'Monthly Master', 'Maintain a 30-day study streak', '{"streak_days": 30}'::jsonb, 100),
('tests_10', 'Test Taker', 'Complete 10 tests', '{"tests_completed": 10}'::jsonb, 30),
('tests_50', 'Test Expert', 'Complete 50 tests', '{"tests_completed": 50}'::jsonb, 75),
('tests_100', 'Century', 'Complete 100 tests', '{"tests_completed": 100}'::jsonb, 150),
('interview_1', 'Interview Rookie', 'Complete your first mock interview', '{"interviews_completed": 1}'::jsonb, 15),
('interview_10', 'Interview Pro', 'Complete 10 mock interviews', '{"interviews_completed": 10}'::jsonb, 50),
('material_10', 'Bookworm', 'Read 10 study materials', '{"materials_read": 10}'::jsonb, 20),
('material_50', 'Scholar', 'Read 50 study materials', '{"materials_read": 50}'::jsonb, 60),
('video_10', 'Video Learner', 'Watch 10 educational videos', '{"videos_watched": 10}'::jsonb, 15),
('high_scorer', 'High Scorer', 'Score above 90% in 5 tests', '{"high_scores": 5}'::jsonb, 40),
('subject_master', 'Subject Master', 'Score above 85% in 10 tests of the same subject', '{"subject_mastery": 10}'::jsonb, 75),
('early_bird', 'Early Bird', 'Study before 7 AM for 5 consecutive days', '{"early_sessions": 5}'::jsonb, 30);

-- ============================================================================
-- SAMPLE STUDY MATERIALS
-- ============================================================================

INSERT INTO study_materials (subject_id, topic_id, title, description, difficulty_level, content, estimated_time_minutes, tags) VALUES
(1, 1, 'Ancient India: Indus Valley to Mauryas', 'Detailed chronological guide from Pre-Harappan era to the fall of Mauryas', 'beginner',
'# Ancient India: A Chronological Deep Dive

## 1. The Indus Valley Civilization (3300-1300 BC)

### Timeline
- **3300-2600 BC**: Early Harappan Phase
- **2600-1900 BC**: Mature Harappan Phase
- **1900-1300 BC**: Late Harappan Phase

### Key Sites
- **Harappa** (1921) - Daya Ram Sahni
- **Mohenjo-Daro** (1922) - R.D. Banerjee
- **Lothal** (1954) - S.R. Rao (Dockyard)
- **Dholavira** (1990) - R.S. Bisht

## 2. The Vedic Age (1500-600 BC)

### Early Vedic (1500-1000 BC)
- Composition of Rig Veda
- Battle of Ten Kings

### Later Vedic (1000-600 BC)
- Discovery of Iron
- 16 Mahajanapadas

## 3. The Mauryan Empire (322-185 BC)

### Key Events
- **322 BC**: Chandragupta Maurya founds empire
- **268 BC**: Ashoka crowned
- **261 BC**: Kalinga War
- **185 BC**: End of Mauryan Empire', 60, ARRAY['history', 'ancient india', 'upsc', 'mauryas', 'indus valley']),

(2, 6, 'Constitution Framework', 'Preamble, Schedules, Parts of Indian Constitution', 'beginner',
'# Indian Constitution Basics

## Preamble
- "Identity Card" of Constitution
- Keywords: Sovereign, Socialist, Secular, Democratic, Republic
- Modified by 42nd Amendment (1976)

## Schedules (12 Total)
1. **First Schedule**: States and UTs
2. **Second Schedule**: Emoluments
3. **Seventh Schedule**: Division of Powers (Union, State, Concurrent Lists)
4. **Eighth Schedule**: Languages (22)
5. **Tenth Schedule**: Anti-Defection Law
6. **Eleventh Schedule**: Panchayats
7. **Twelfth Schedule**: Municipalities

## Fundamental Rights (Part III)
- **Articles 12-35**
- Right to Equality (14-18)
- Right to Freedom (19-22)
- Right against Exploitation (23-24)
- Right to Freedom of Religion (25-28)
- Cultural and Educational Rights (29-30)
- Right to Constitutional Remedies (32) - "Heart and Soul"', 60, ARRAY['polity', 'constitution', 'upsc', 'fundamental rights']),

(8, 11, 'SSC Reasoning Basics', 'Series, Coding, Analogy for SSC exams', 'beginner',
'# SSC Reasoning Guide

## 1. Number Series
- Look for: differences, squares, cubes, prime numbers
- Example: 2, 6, 12, 20, ?
  - Differences: 4, 6, 8... Next is 10
  - Answer: 30

## 2. Coding-Decoding
- Alphabet positions: A=1, B=2, ..., Z=26
- EJOTY trick: E=5, J=10, O=15, T=20, Y=25
- Opposite pairs: A↔Z, B↔Y, C↔X

## 3. Analogy
- Doctor : Hospital :: Teacher : School
- 5 : 25 :: 6 : 36 (square relationship)

## 4. Blood Relations
- Mother''s/Father''s brother = Uncle
- Mother''s/Father''s sister = Aunt
- Brother''s/Sister''s son = Nephew
- Brother''s/Sister''s daughter = Niece', 45, ARRAY['reasoning', 'ssc', 'series', 'coding']),

(9, NULL, 'SSC Arithmetic Basics', 'Percentage, Profit Loss, SI/CI', 'beginner',
'# SSC Arithmetic

## 1. Percentage
- Base is 100
- Decrease 10% then Increase 10% = 1% Loss always
- Formula: (x²/100) loss

## 2. Profit & Loss
- Profit % = (Profit/CP) × 100
- Loss % = (Loss/CP) × 100
- Discount is always on Marked Price (MP)
- SP = MP - Discount

## 3. Simple Interest (SI)
- SI = (P × R × T) / 100
- P = Principal, R = Rate, T = Time

## 4. Compound Interest (CI)
- A = P(1 + R/100)^T
- CI = A - P
- Difference between CI and SI for 2 years: P(R/100)²', 60, ARRAY['arithmetic', 'ssc', 'percentage', 'profit loss', 'interest']);

-- ============================================================================
-- SAMPLE VIDEOS
-- ============================================================================

INSERT INTO videos (subject_id, title, description, youtube_video_id, duration_seconds, difficulty_level, tags) VALUES
(1, 'Ancient India - Complete History', 'Comprehensive coverage of Ancient Indian History from Indus Valley to Guptas', 'dQw4w9WgXcQ', 3600, 'beginner', ARRAY['history', 'ancient india', 'upsc']),
(2, 'Indian Constitution - Basics', 'Fundamentals of Indian Constitution, Preamble, and Fundamental Rights', 'dQw4w9WgXcQ', 2400, 'beginner', ARRAY['polity', 'constitution', 'upsc']),
(8, 'SSC Reasoning Tricks', 'Quick tricks and shortcuts for SSC reasoning questions', 'dQw4w9WgXcQ', 1800, 'intermediate', ARRAY['reasoning', 'ssc', 'tricks']),
(9, 'Quantitative Aptitude - Speed Maths', 'Fast calculation techniques for competitive exams', 'dQw4w9WgXcQ', 2100, 'intermediate', ARRAY['quant', 'ssc', 'speed maths']),
(13, 'Banking Awareness - RBI Functions', 'Complete guide to RBI functions and monetary policy', 'dQw4w9WgXcQ', 1500, 'beginner', ARRAY['banking', 'rbi', 'awareness']);

-- ============================================================================
-- SAMPLE SYLLABUS DOCUMENTS
-- ============================================================================

INSERT INTO syllabus_documents (exam_category_id, subject_id, year, title, description, content) VALUES
(1, 1, 2024, 'UPSC History Syllabus 2024', 'Complete History syllabus for UPSC CSE 2024', 
'# UPSC History Syllabus 2024

## Paper I - Ancient India
- Indus Valley Civilization
- Vedic Period
- Mauryan Empire
- Post-Mauryan Period
- Gupta Empire

## Paper I - Medieval India
- Delhi Sultanate
- Mughal Empire
- Regional Kingdoms
- Bhakti and Sufi Movements

## Paper I - Modern India
- British Expansion
- Revolt of 1857
- Freedom Struggle
- Constitutional Development'),

(2, 2, 2024, 'UPSC Polity Syllabus 2024', 'Indian Polity and Governance syllabus', 
'# UPSC Polity Syllabus 2024

## Constitution
- Historical Background
- Making of Constitution
- Salient Features
- Preamble

## Union and States
- Parliament
- Executive
- Judiciary
- Centre-State Relations

## Local Government
- Panchayati Raj
- Municipalities
- 73rd and 74th Amendments'),

(2, 8, 2024, 'SSC CGL Syllabus 2024', 'Complete SSC CGL Tier-I and Tier-II syllabus',
'# SSC CGL Syllabus 2024

## Tier-I

### General Intelligence and Reasoning
- Analogies
- Similarities and Differences
- Problem Solving
- Analysis and Judgment

### Quantitative Aptitude
- Number Systems
- Computation of Whole Numbers
- Decimals and Fractions
- Percentages
- Ratio and Proportion

### English Comprehension
- Vocabulary
- Grammar
- Sentence Structure
- Comprehension

### General Awareness
- Current Events
- History
- Geography
- Economics');

-- ============================================================================
-- SAMPLE DEMO USER (Password: demo123)
-- ============================================================================

-- Note: In production, use proper password hashing with bcrypt
-- This is just for demonstration
INSERT INTO users (email, password_hash, full_name, target_exam, email_verified, is_active) VALUES
('demo@examprep.ai', crypt('demo123', gen_salt('bf')), 'Demo User', 'UPSC CSE', true, true);

-- ============================================================================
-- VERIFICATION QUERIES
-- ============================================================================

-- Count records in each table
DO $$
BEGIN
    RAISE NOTICE 'Seed Data Summary:';
    RAISE NOTICE '==================';
    RAISE NOTICE 'Exam Categories: %', (SELECT COUNT(*) FROM exam_categories);
    RAISE NOTICE 'Subjects: %', (SELECT COUNT(*) FROM subjects);
    RAISE NOTICE 'Topics: %', (SELECT COUNT(*) FROM topics);
    RAISE NOTICE 'Questions: %', (SELECT COUNT(*) FROM questions);
    RAISE NOTICE 'Achievements: %', (SELECT COUNT(*) FROM achievements);
    RAISE NOTICE 'Study Materials: %', (SELECT COUNT(*) FROM study_materials);
    RAISE NOTICE 'Videos: %', (SELECT COUNT(*) FROM videos);
    RAISE NOTICE 'Syllabus Documents: %', (SELECT COUNT(*) FROM syllabus_documents);
    RAISE NOTICE 'Users: %', (SELECT COUNT(*) FROM users);
    RAISE NOTICE '==================';
END $$;

-- ============================================================================
-- END OF SEED DATA
-- ============================================================================
