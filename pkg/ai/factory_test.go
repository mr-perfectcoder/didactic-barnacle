package ai

import (
	"testing"
)

func TestNewAIService(t *testing.T) {
	tests := []struct {
		provider     string
		expectedName string
	}{
		{"gemini", "gemini"},
		{"google", "gemini"},
		{"genai", "gemini"},
		{"", "gemini"},
		{"openai", "openai"},
		{"chatgpt", "openai"},
		{"claude", "claude"},
		{"anthropic", "claude"},
	}

	for _, tc := range tests {
		t.Run(tc.provider, func(t *testing.T) {
			svc, err := NewAIService(tc.provider, "dummy-key", "")
			if err != nil {
				t.Fatalf("unexpected error for %s: %v", tc.provider, err)
			}
			if svc.ProviderName() != tc.expectedName {
				t.Errorf("expected provider %s, got %s", tc.expectedName, svc.ProviderName())
			}
		})
	}

	_, err := NewAIService("unknown-provider", "key", "")
	if err == nil {
		t.Errorf("expected error for unknown provider, got nil")
	}
}
