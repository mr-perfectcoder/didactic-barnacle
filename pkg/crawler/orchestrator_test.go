package crawler

import (
	"context"
	"testing"
	"time"

	"poc-hire/pkg/ai"
	"poc-hire/pkg/domain"
	"poc-hire/pkg/plugins"
)

type mockCrawlerPlugin struct {
	name string
}

func (m *mockCrawlerPlugin) Name() string {
	return m.name
}

func (m *mockCrawlerPlugin) Supports(target domain.PortalTarget) bool {
	return target.PortalType == m.name
}

func (m *mockCrawlerPlugin) Search(ctx context.Context, target domain.PortalTarget, query domain.SearchQuery) ([]domain.Job, error) {
	return []domain.Job{
		{
			ID:          "job-1",
			Title:       "Software Engineer",
			Company:     target.Company,
			ApplyURL:    "https://example.com/job-1",
			PortalType:  m.name,
			IsActive:    true,
			Description: "Full stack software engineer with React and Node experience.",
			CrawledAt:   time.Now(),
		},
	}, nil
}

func (m *mockCrawlerPlugin) FetchDetails(ctx context.Context, target domain.PortalTarget, job domain.Job) (*domain.Job, error) {
	return &job, nil
}

func TestOrchestratorRun(t *testing.T) {
	registry := &plugins.Registry{}
	mockP := &mockCrawlerPlugin{name: "mock-portal"}
	registry.Register(mockP)

	aiClient := ai.NewGeminiClient("", "gemini-2.5-flash")
	orch := NewOrchestrator(registry, aiClient, 2)

	targets := []domain.PortalTarget{
		{
			Company:    "Mock Corp",
			PortalType: "mock-portal",
			BaseURL:    "https://example.com",
			Enabled:    true,
		},
	}

	ctx := context.Background()
	query := domain.SearchQuery{
		RawQuery:       "Software Engineer",
		ExcludeExpired: true,
	}

	result, err := orch.Run(ctx, "Software Engineer", targets, query)
	if err != nil {
		t.Fatalf("Orchestrator Run failed: %v", err)
	}

	if result.TotalCrawled != 1 {
		t.Errorf("expected 1 crawled job, got %d", result.TotalCrawled)
	}

	if len(result.ScoredJobs) != 1 {
		t.Errorf("expected 1 scored job, got %d", len(result.ScoredJobs))
	}
}
