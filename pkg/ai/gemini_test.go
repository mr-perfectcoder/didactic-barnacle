package ai

import (
	"context"
	"testing"

	"poc-hire/pkg/domain"
)

func TestFallbackCriteria(t *testing.T) {
	input := "5 years MERN job"
	criteria := fallbackCriteria(input)

	if criteria.OriginalPrompt != input {
		t.Errorf("expected original prompt %s, got %s", input, criteria.OriginalPrompt)
	}

	if len(criteria.CoreSkills) == 0 {
		t.Errorf("expected non-empty core skills in fallback")
	}
}

func TestFallbackScoring(t *testing.T) {
	criteria := &domain.SearchCriteria{
		RoleTitle:  "Software Engineer",
		CoreSkills: []string{"Go", "React"},
	}

	jobs := []domain.Job{
		{ID: "1", Title: "Go Developer", Company: "Acme"},
	}

	scored := fallbackScoring(criteria, jobs)
	if len(scored) != 1 {
		t.Fatalf("expected 1 scored job, got %d", len(scored))
	}

	if scored[0].MatchScore <= 0 {
		t.Errorf("expected positive match score, got %d", scored[0].MatchScore)
	}
}

func TestGeminiClientFallbackWithoutKey(t *testing.T) {
	client := NewGeminiClient("", "gemini-2.5-flash")
	ctx := context.Background()

	criteria, err := client.ExtractSearchCriteria(ctx, "5 years Golang engineer")
	if err != nil {
		t.Fatalf("unexpected error without key: %v", err)
	}

	if criteria.RoleTitle != "5 years Golang engineer" {
		t.Errorf("expected fallback role title, got %s", criteria.RoleTitle)
	}
}
