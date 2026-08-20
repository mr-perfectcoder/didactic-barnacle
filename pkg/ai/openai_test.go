package ai

import (
	"context"
	"testing"
)

func TestOpenAIClientFallbackWithoutKey(t *testing.T) {
	client := NewOpenAIClient("", "gpt-4o")
	ctx := context.Background()

	criteria, err := client.ExtractSearchCriteria(ctx, "5 years MERN job")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if criteria.OriginalPrompt != "5 years MERN job" {
		t.Errorf("expected original prompt, got %s", criteria.OriginalPrompt)
	}

	if client.ProviderName() != "openai" {
		t.Errorf("expected provider name openai, got %s", client.ProviderName())
	}
}
