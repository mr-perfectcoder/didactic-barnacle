package domain

import "context"

// AIService defines the contract for any LLM provider (Gemini, OpenAI, Claude, etc.).
type AIService interface {
	// ProviderName returns the identifier of the AI provider (e.g. "gemini", "openai", "claude").
	ProviderName() string

	// ExtractSearchCriteria parses a natural language prompt into structured search criteria.
	ExtractSearchCriteria(ctx context.Context, userInput string) (*SearchCriteria, error)

	// EvaluateAndScoreJobs evaluates candidate fit, freshness, and scores a list of crawled jobs.
	EvaluateAndScoreJobs(ctx context.Context, criteria *SearchCriteria, jobs []Job) ([]ScoredJob, error)
}
