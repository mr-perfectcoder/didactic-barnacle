package ai

import (
	"fmt"
	"strings"

	"poc-hire/pkg/domain"
)

// ProviderType represents supported AI model providers.
type ProviderType string

const (
	ProviderGemini ProviderType = "gemini"
	ProviderOpenAI ProviderType = "openai"
	ProviderClaude ProviderType = "claude"
)

// NewAIService constructs the requested AI provider (Gemini, OpenAI, or Claude).
func NewAIService(provider string, apiKey string, model string) (domain.AIService, error) {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "gemini", "google", "genai", "":
		return NewGeminiClient(apiKey, model), nil
	case "openai", "chatgpt":
		return NewOpenAIClient(apiKey, model), nil
	case "claude", "anthropic":
		return NewClaudeClient(apiKey, model), nil
	default:
		return nil, fmt.Errorf("unsupported AI provider: %s (supported: gemini, openai, claude)", provider)
	}
}
