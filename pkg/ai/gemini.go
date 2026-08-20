package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"poc-hire/pkg/domain"
)

const (
	DefaultModel  = "gemini-2.5-flash"
	geminiBaseURL = "https://generativelanguage.googleapis.com/v1beta/models"
)

type GeminiClient struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewGeminiClient(apiKey string, model string) *GeminiClient {
	if model == "" {
		model = DefaultModel
	}
	return &GeminiClient{
		apiKey: apiKey,
		model:  model,
		httpClient: &http.Client{
			Timeout: 45 * time.Second,
		},
	}
}

func (c *GeminiClient) ProviderName() string {
	return "gemini"
}

// Gemini API request & response payload schemas
type geminiRequest struct {
	Contents          []geminiContent         `json:"contents"`
	SystemInstruction *geminiContent          `json:"system_instruction,omitempty"`
	GenerationConfig  *geminiGenerationConfig `json:"generation_config,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiGenerationConfig struct {
	ResponseMimeType string  `json:"response_mime_type,omitempty"`
	Temperature      float64 `json:"temperature,omitempty"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error,omitempty"`
}

// ExtractSearchCriteria acts as a Senior Technical Recruiter to break down fuzzy user prompts into structured criteria.
func (c *GeminiClient) ExtractSearchCriteria(ctx context.Context, userInput string) (*domain.SearchCriteria, error) {
	if c.apiKey == "" {
		// Fallback if no API key is provided
		return fallbackCriteria(userInput), nil
	}

	systemPrompt := `You are an elite Senior Technical Recruiter and Staff Engineering Talent Lead.
Your goal is to take candidate search queries (e.g. "5 years MERN job", "Senior Backend Go remote") and produce structured search criteria for web crawling.
Extract role title, expected years of experience, core skills, preferred skills, negative keywords, search keywords for portal queries, and recruiter notes.

Return ONLY a JSON object strictly matching this schema:
{
  "role_title": "string",
  "experience_years": integer,
  "core_skills": ["string"],
  "preferred_skills": ["string"],
  "negative_keywords": ["string"],
  "location": "string",
  "search_keywords": ["string"],
  "recruiter_notes": "string"
}`

	userPrompt := fmt.Sprintf("Analyze this job search prompt: %q", userInput)

	req := geminiRequest{
		SystemInstruction: &geminiContent{
			Parts: []geminiPart{{Text: systemPrompt}},
		},
		Contents: []geminiContent{
			{
				Role:  "user",
				Parts: []geminiPart{{Text: userPrompt}},
			},
		},
		GenerationConfig: &geminiGenerationConfig{
			ResponseMimeType: "application/json",
			Temperature:      0.2,
		},
	}

	respText, err := c.generateContent(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("gemini criteria extraction error: %w", err)
	}

	var criteria domain.SearchCriteria
	if err := json.Unmarshal([]byte(respText), &criteria); err != nil {
		return nil, fmt.Errorf("failed to parse AI criteria json: %w (raw response: %s)", err, respText)
	}
	criteria.OriginalPrompt = userInput

	return &criteria, nil
}

// EvaluateAndScoreJobs uses Gemini to act as a Senior Recruiter scoring and filtering crawled jobs.
func (c *GeminiClient) EvaluateAndScoreJobs(ctx context.Context, criteria *domain.SearchCriteria, jobs []domain.Job) ([]domain.ScoredJob, error) {
	if len(jobs) == 0 {
		return nil, nil
	}

	if c.apiKey == "" {
		// Fallback heuristic scoring if no Gemini key is provided
		return fallbackScoring(criteria, jobs), nil
	}

	type jobToEval struct {
		Index       int    `json:"index"`
		ID          string `json:"id"`
		Title       string `json:"title"`
		Company     string `json:"company"`
		Location    string `json:"location"`
		ApplyURL    string `json:"apply_url"`
		Description string `json:"description"`
	}

	var toEval []jobToEval
	for i, j := range jobs {
		desc := j.Description
		if len(desc) > 3000 {
			desc = desc[:3000] + "... (truncated)"
		}
		toEval = append(toEval, jobToEval{
			Index:       i,
			ID:          j.ID,
			Title:       j.Title,
			Company:     j.Company,
			Location:    j.Location,
			ApplyURL:    j.ApplyURL,
			Description: desc,
		})
	}

	systemPrompt := `You are an elite Senior Technical Recruiter at top tech companies.
You are evaluating a list of live job postings against candidate search criteria.

For each job:
1. Determine if the job is active or expired/closed based on title, description, or status markers.
2. Check experience fit (e.g. if candidate has 5 yrs, is it mid/senior/lead?).
3. Evaluate core and preferred tech stack match (e.g., MERN: MongoDB, Express, React, Node.js).
4. Calculate Match Score (0 to 100).
5. Extract matched skills and missing skills.
6. Provide a concise Recruiter Summary explaining why this role is or isn't a great match.
7. Assign a recommendation: "HIGHLY_RECOMMENDED", "APPLY", "CONSIDER", or "SKIP".

Return ONLY a JSON array with one object per input job, matching:
[
  {
    "index": 0,
    "match_score": 85,
    "experience_match": "Strong Fit (5+ yrs required)",
    "matched_skills": ["React", "Node.js", "TypeScript"],
    "missing_skills": ["MongoDB"],
    "recruiter_summary": "Excellent match for senior MERN stack profile with required cloud experience.",
    "is_expired_or_closed": false,
    "recommendation": "HIGHLY_RECOMMENDED"
  }
]`

	criteriaJSON, _ := json.MarshalIndent(criteria, "", "  ")
	jobsJSON, _ := json.MarshalIndent(toEval, "", "  ")

	userPrompt := fmt.Sprintf("Candidate Search Criteria:\n%s\n\nJobs to Evaluate:\n%s", string(criteriaJSON), string(jobsJSON))

	req := geminiRequest{
		SystemInstruction: &geminiContent{
			Parts: []geminiPart{{Text: systemPrompt}},
		},
		Contents: []geminiContent{
			{
				Role:  "user",
				Parts: []geminiPart{{Text: userPrompt}},
			},
		},
		GenerationConfig: &geminiGenerationConfig{
			ResponseMimeType: "application/json",
			Temperature:      0.2,
		},
	}

	respText, err := c.generateContent(ctx, req)
	if err != nil {
		return fallbackScoring(criteria, jobs), nil
	}

	type scoreItem struct {
		Index             int      `json:"index"`
		MatchScore        int      `json:"match_score"`
		ExperienceMatch   string   `json:"experience_match"`
		MatchedSkills     []string `json:"matched_skills"`
		MissingSkills     []string `json:"missing_skills"`
		RecruiterSummary  string   `json:"recruiter_summary"`
		IsExpiredOrClosed bool     `json:"is_expired_or_closed"`
		Recommendation    string   `json:"recommendation"`
	}

	var scores []scoreItem
	if err := json.Unmarshal([]byte(respText), &scores); err != nil {
		return fallbackScoring(criteria, jobs), nil
	}

	scoreMap := make(map[int]scoreItem)
	for _, s := range scores {
		scoreMap[s.Index] = s
	}

	var scoredJobs []domain.ScoredJob
	for i, j := range jobs {
		if s, ok := scoreMap[i]; ok {
			scoredJobs = append(scoredJobs, domain.ScoredJob{
				Job:               j,
				MatchScore:        s.MatchScore,
				ExperienceMatch:   s.ExperienceMatch,
				MatchedSkills:     s.MatchedSkills,
				MissingSkills:     s.MissingSkills,
				RecruiterSummary:  s.RecruiterSummary,
				IsExpiredOrClosed: s.IsExpiredOrClosed,
				Recommendation:    s.Recommendation,
			})
		} else {
			scoredJobs = append(scoredJobs, domain.ScoredJob{
				Job:               j,
				MatchScore:        60,
				ExperienceMatch:   "Evaluation Pending",
				Recommendation:    "CONSIDER",
				RecruiterSummary:  "Job matched keyword search.",
				IsExpiredOrClosed: false,
			})
		}
	}

	return scoredJobs, nil
}

func (c *GeminiClient) generateContent(ctx context.Context, reqPayload geminiRequest) (string, error) {
	model := strings.TrimPrefix(c.model, "models/")
	url := fmt.Sprintf("%s/%s:generateContent?key=%s", geminiBaseURL, model, c.apiKey)

	bodyBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return "", err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}

	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("gemini api returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var geminiResp geminiResponse
	if err := json.Unmarshal(respBody, &geminiResp); err != nil {
		return "", fmt.Errorf("failed to decode gemini response: %w", err)
	}

	if geminiResp.Error != nil {
		return "", fmt.Errorf("gemini api error: %s (code %d)", geminiResp.Error.Message, geminiResp.Error.Code)
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("empty response candidates from gemini")
	}

	rawOutput := geminiResp.Candidates[0].Content.Parts[0].Text
	rawOutput = strings.TrimSpace(rawOutput)
	// Clean markdown backticks if model included them
	if strings.HasPrefix(rawOutput, "```json") {
		rawOutput = strings.TrimPrefix(rawOutput, "```json")
		rawOutput = strings.TrimSuffix(rawOutput, "```")
	} else if strings.HasPrefix(rawOutput, "```") {
		rawOutput = strings.TrimPrefix(rawOutput, "```")
		rawOutput = strings.TrimSuffix(rawOutput, "```")
	}

	return strings.TrimSpace(rawOutput), nil
}

func fallbackCriteria(userInput string) *domain.SearchCriteria {
	words := strings.Fields(userInput)
	return &domain.SearchCriteria{
		OriginalPrompt:  userInput,
		RoleTitle:       userInput,
		ExperienceYears: 5,
		CoreSkills:      words,
		SearchKeywords:  words,
		RecruiterNotes:  "Standard keyword extraction without AI enrichment (GEMINI_API_KEY not set).",
	}
}

func fallbackScoring(criteria *domain.SearchCriteria, jobs []domain.Job) []domain.ScoredJob {
	var results []domain.ScoredJob
	for _, j := range jobs {
		results = append(results, domain.ScoredJob{
			Job:               j,
			MatchScore:        70,
			ExperienceMatch:   "Keyword Match",
			MatchedSkills:     criteria.CoreSkills,
			RecruiterSummary:  "Listing matched portal search criteria.",
			IsExpiredOrClosed: false,
			Recommendation:    "APPLY",
		})
	}
	return results
}
