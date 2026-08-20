package ai

import (
	"context"
	"testing"
)

func TestClaudeClientFallbackWithoutKey(t *testing.T) {
	client := NewClaudeClient("", "claude-3-5-sonnet-20241022")
	ctx := context.Background()

	criteria, err := client.ExtractSearchCriteria(ctx, "5 years MERN job")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if criteria.OriginalPrompt != "5 years MERN job" {
		t.Errorf("expected original prompt, got %s", criteria.OriginalPrompt)
	}

	if client.ProviderName() != "claude" {
		t.Errorf("expected provider name claude, got %s", client.ProviderName())
	}
}
