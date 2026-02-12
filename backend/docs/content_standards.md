# Content Standards & Guidelines

## Question Format Standards

### Structure
Every question must follow this format:

```json
{
  "subject_id": <integer>,
  "topic_id": <integer>,
  "question_text": "<clear, concise question>",
  "question_type": "mcq",
  "difficulty_level": "easy|medium|hard",
  "options": ["Option A", "Option B", "Option C", "Option D"],
  "correct_answer": <0-3>,
  "explanation": "<detailed explanation with reasoning>",
  "marks_positive": 4,
  "marks_negative": -1,
  "time_limit_seconds": 60,
  "is_premium": false,
  "tags": ["tag1", "tag2"],
  "year": <optional: year if PYQ>,
  "source": "<optional: exam name if PYQ>"
}
```

### Quality Requirements

**Question Text:**
- Must be grammatically correct
- Should be unambiguous
- Length: 10-200 words
- Avoid double negatives
- Use proper punctuation

**Options:**
- Exactly 4 options (A, B, C, D)
- Options should be similar in length
- Avoid "All of the above" / "None of the above" unless necessary
- No obvious giveaways in option phrasing

**Explanation:**
- Minimum 50 words
- Must explain WHY the correct answer is right
- Should briefly mention why wrong options are incorrect
- Include relevant facts, formulas, or context
- Use bullet points for clarity

**Difficulty Distribution:**
- Easy: 30% (Foundation level, direct recall)
- Medium: 50% (Application, understanding)
- Hard: 20% (Analysis, advanced concepts)

**Tags:**
- Minimum 2 tags per question
- Use consistent tag naming (lowercase, hyphen-separated)
- Examples: `ancient-history`, `vedic-period`, `polity-basics`

---

## Study Material Template

### File Structure

```markdown
# <Material Title>

**Subject:** <Subject Name>  
**Topic:** <Topic Name>  
**Difficulty:** Beginner | Intermediate | Advanced  
**Reading Time:** <X minutes>  
**Last Updated:** <Date>

---

## Overview

Brief 2-3 sentence introduction to what this material covers.

---

## Table of Contents

1. [Introduction](#introduction)
2. [Core Concepts](#core-concepts)
3. [Detailed Explanation](#detailed-explanation)
4. [Key Points to Remember](#key-points)
5. [Practice Questions](#practice-questions)
6. [Further Reading](#further-reading)

---

## Introduction

Detailed introduction explaining the importance and context of the topic.

---

## Core Concepts

### Concept 1: Name
Explanation with examples...

### Concept 2: Name
Explanation with examples...

---

## Detailed Explanation

In-depth coverage with:
- Historical context (if applicable)
- Formulas/definitions
- Real-world examples
- Diagrams/charts (described in text)

---

## Key Points to Remember

- ✓ Point 1
- ✓ Point 2
- ✓ Point 3
- ✓ Point 4
- ✓ Point 5

---

## Practice Questions

1. **Question 1:** <question>
   - **Answer:** <explanation>

2. **Question 2:** <question>
   - **Answer:** <explanation>

---

## Further Reading

- Resource 1: Description
- Resource 2: Description

---

**Tags:** `tag1`, `tag2`, `tag3`
```

### Quality Requirements

**Length Guidelines:**
- Beginner: 1,500 - 3,000 words
- Intermediate: 3,000 - 6,000 words
- Advanced: 6,000 - 10,000 words

**Writing Style:**
- Clear and concise
- Active voice preferred
- Short paragraphs (3-4 sentences max)
- Use headings and subheadings liberally
- Include examples for every concept

**Formatting:**
- Use markdown formatting
- Bold for important terms
- Italic for emphasis
- Code blocks for formulas/equations
- Lists for enumeration

---

## Video Curation Criteria

### Mandatory Fields

```json
{
  "subject_id": <integer>,
  "topic_id": <integer>,
  "title": "<descriptive title>",
  "description": "<2-3 sentence description>",
  "youtube_video_id": "<11-character ID>",
  "thumbnail_url": "https://img.youtube.com/vi/<video_id>/maxresdefault.jpg",
  "duration_seconds": <integer>,
  "difficulty_level": "beginner|intermediate|advanced",
  "tags": ["tag1", "tag2"],
  "channel_name": "<YouTube channel>",
  "view_count": <optional>,
  "is_premium": false
}
```

### Selection Criteria

**Content Quality:**
- Clear audio (no background noise)
- Good video quality (minimum 720p)
- Proper lighting and visuals
- Accurate information
- Well-structured presentation

**Educational Value:**
- Covers topic comprehensively
- Provides examples
- Uses visual aids effectively
- Suitable for target difficulty level

**Channel Credibility:**
- Reputable educational channel
- Consistent quality content
- Good viewer ratings
- Active and maintained

**Copyright & Licensing:**
- Must be publicly available
- No copyright strikes
- Creative Commons or fair use compliant
- Proper attribution given

**Duration:**
- Beginner: 5-15 minutes
- Intermediate: 15-30 minutes
- Advanced: 30-60 minutes

### Prohibited Content
- ✗ Copyrighted paid content
- ✗ Low-quality audio/video
- ✗ Misleading or incorrect information
- ✗ Promotional/advertisement-heavy videos
- ✗ Unverified sources

---

## Content Review Checklist

Before adding content to production database:

### Questions
- [ ] Grammatically correct
- [ ] Answer verified by SME
- [ ] Explanation is comprehensive
- [ ] Tags are relevant
- [ ] Difficulty level is appropriate
- [ ] No offensive content
- [ ] Options are balanced

### Study Materials
- [ ] Fact-checked
- [ ] Properly formatted in Markdown
- [ ] All headings follow hierarchy
- [ ] Length meets guidelines
- [ ] Key points summarized
- [ ] Practice questions included
- [ ] Tags added

### Videos
- [ ] YouTube link verified (not broken)
- [ ] Duration extracted correctly
- [ ] Content matches description
- [ ] Channel is credible
- [ ] No copyright issues
- [ ] Thumbnail loads properly

---

## Naming Conventions

**Subjects:** Title Case (e.g., "Indian History", "Quantitative Aptitude")  
**Topics:** Title Case (e.g., "Ancient India", "Linear Equations")  
**Tags:** lowercase-with-hyphens (e.g., "mughal-empire", "profit-loss")  
**Files:** lowercase_with_underscores (e.g., `ancient_india_notes.md`)

---

## Version Control

- All content changes should be tracked
- Include "Last Updated" date in materials
- Mark questions as "Revised" if answer changes
- Keep changelog for major updates
