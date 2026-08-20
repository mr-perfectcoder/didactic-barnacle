---
name: recruiter-ai-evaluator
description: >-
  Use this skill when modifying Gemini AI prompts, tuning candidate-job fit scoring logic, updating structured JSON extraction, or adding resume matching workflows in poc-hire.
alwaysApply: true
---

# Recruiter AI Evaluator & Prompt Tuning Guide

This skill provides step-by-step instructions for enhancing the Google Gemini AI integration in `poc-hire`, ensuring structured JSON outputs, accurate score distributions, and recruiter persona alignment.

---

## AI Persona & Responsibilities

The Gemini AI engine operates as a **Senior Technical Recruiter & Talent Architect**.

Key Responsibilities:
1. **Query & Intent Parsing**: Extract years of experience, primary technologies, level (Junior, Mid, Senior, Staff, Principal), and domain specialization from natural language queries.
2. **Fit & Gap Analysis**: Match job description requirements against parsed query criteria or candidate resumes.
3. **Scoring Rubric (0-100%)**:
   - `90-100%`: Perfect match across core tech stack, seniority, and domain.
   - `75-89%`: Strong match; minor missing nice-to-haves.
   - `50-74%`: Partial match; transferable skills present but noticeable experience or skill gaps.
   - `<50%`: Weak match / mismatch.

---

## Modifying AI Workflows in `pkg/ai/gemini.go`

### Step 1: Enforce Deterministic JSON Schemas
Always prompt Gemini for strict JSON responses and strip any markdown backticks before parsing:
```go
// Clean response markdown blocks if present
cleanJSON := strings.TrimSpace(respText)
cleanJSON = strings.TrimPrefix(cleanJSON, "```json")
cleanJSON = strings.TrimPrefix(cleanJSON, "```")
cleanJSON = strings.TrimSuffix(cleanJSON, "```")
cleanJSON = strings.TrimSpace(cleanJSON)
```

### Step 2: Implement Fallback Scoring
If the Gemini API returns an unparseable response or hits rate limits, ensure graceful fallback scoring using keyword heuristics rather than failing the crawl pipeline:
```go
func fallbackFitScore(job domain.Job, query domain.SearchQuery) domain.ScoredJob {
    // Keyword match calculation fallback
}
```

### Step 3: Context & Token Management
- Respect token limits by passing truncated summaries of job descriptions (first 2,000 characters) when scoring batches of jobs.
- Always propagate `context.Context` to Gemini API calls to allow timeouts and user cancellation.

### Step 4: Verification & Testing
Test the AI evaluator with standard sample queries:
```bash
export GEMINI_API_KEY="your_api_key"
./bin/poc-hire -q "Senior Go Distributed Systems Engineer 5+ years" -c adobe --md test_report.md
```
Verify that `test_report.md` includes:
- Fit scores
- Matched skills
- Skill gaps
- Recruiter assessment notes
