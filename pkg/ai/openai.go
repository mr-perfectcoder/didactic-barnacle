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
	DefaultOpenAIModel = "gpt-4o"
	openAIBaseURL      = "https://api.openai.com/v1/chat/completions"
)

type OpenAIClient struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewOpenAIClient(apiKey string, model string) *OpenAIClient {
	if model == "" {
		model = DefaultOpenAIModel
	}
	return &OpenAIClient{
		apiKey: apiKey,
		model:  model,
		httpClient: &http.Client{
			Timeout: 45 * time.Second,
		},
	}
}

func (c *OpenAIClient) ProviderName() string {
	return "openai"
}

type openAIChatRequest struct {
	Model          string              `json:"model"`
	Messages       []openAIChatMessage `json:"messages"`
	Temperature    float64             `json:"temperature"`
	ResponseFormat *openAIRespFormat   `json:"response_format,omitempty"`
}

type openAIChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIRespFormat struct {
	Type string `json:"type"`
}

type openAIChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

func (c *OpenAIClient) ExtractSearchCriteria(ctx context.Context, userInput string) (*domain.SearchCriteria, error) {
	if c.apiKey == "" {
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

	req := openAIChatRequest{
		Model: c.model,
		Messages: []openAIChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature:    0.2,
		ResponseFormat: &openAIRespFormat{Type: "json_object"},
	}

	respText, err := c.sendChatCompletion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("openai criteria extraction error: %w", err)
	}

	var criteria domain.SearchCriteria
	if err := json.Unmarshal([]byte(respText), &criteria); err != nil {
		return nil, fmt.Errorf("failed to parse openai criteria json: %w (raw response: %s)", err, respText)
	}
	criteria.OriginalPrompt = userInput

	return &criteria, nil
}

func (c *OpenAIClient) EvaluateAndScoreJobs(ctx context.Context, criteria *domain.SearchCriteria, jobs []domain.Job) ([]domain.ScoredJob, error) {
	if len(jobs) == 0 {
		return nil, nil
	}

	if c.apiKey == "" {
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

Return ONLY a JSON object with a "jobs" array containing one object per input job, matching:
{
  "jobs": [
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
  ]
}`

	criteriaJSON, _ := json.MarshalIndent(criteria, "", "  ")
	jobsJSON, _ := json.MarshalIndent(toEval, "", "  ")

	userPrompt := fmt.Sprintf("Candidate Search Criteria:\n%s\n\nJobs to Evaluate:\n%s", string(criteriaJSON), string(jobsJSON))

	req := openAIChatRequest{
		Model: c.model,
		Messages: []openAIChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature:    0.2,
		ResponseFormat: &openAIRespFormat{Type: "json_object"},
	}

	respText, err := c.sendChatCompletion(ctx, req)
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

	type scoreWrapper struct {
		Jobs []scoreItem `json:"jobs"`
	}

	var wrapper scoreWrapper
	if err := json.Unmarshal([]byte(respText), &wrapper); err != nil {
		return fallbackScoring(criteria, jobs), nil
	}

	scoreMap := make(map[int]scoreItem)
	for _, s := range wrapper.Jobs {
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

func (c *OpenAIClient) sendChatCompletion(ctx context.Context, reqPayload openAIChatRequest) (string, error) {
	bodyBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal openai request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, openAIBaseURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create openai request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("openai request error: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read openai response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("openai api returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var chatResp openAIChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal openai response: %w", err)
	}

	if chatResp.Error != nil {
		return "", fmt.Errorf("openai error: %s", chatResp.Error.Message)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("empty choices from openai")
	}

	return strings.TrimSpace(chatResp.Choices[0].Message.Content), nil
}
