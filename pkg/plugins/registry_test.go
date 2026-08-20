package plugins

import (
	"context"
	"testing"

	"poc-hire/pkg/domain"
)

type mockPlugin struct {
	name string
}

func (m *mockPlugin) Name() string {
	return m.name
}

func (m *mockPlugin) Supports(target domain.PortalTarget) bool {
	return target.PortalType == m.name
}

func (m *mockPlugin) Search(ctx context.Context, target domain.PortalTarget, query domain.SearchQuery) ([]domain.Job, error) {
	return []domain.Job{{ID: "1", Title: "Mock Job", Company: target.Company}}, nil
}

func (m *mockPlugin) FetchDetails(ctx context.Context, target domain.PortalTarget, job domain.Job) (*domain.Job, error) {
	return &job, nil
}

func TestRegistry(t *testing.T) {
	r := &Registry{
		plugins: make(map[string]domain.CrawlerPlugin),
	}

	p := &mockPlugin{name: "test-plugin"}
	r.Register(p)

	retrieved, err := r.Get("test-plugin")
	if err != nil {
		t.Fatalf("expected plugin, got error: %v", err)
	}
	if retrieved.Name() != "test-plugin" {
		t.Errorf("expected test-plugin, got %s", retrieved.Name())
	}

	target := domain.PortalTarget{
		Company:    "Test Corp",
		PortalType: "test-plugin",
	}

	found, err := r.FindForTarget(target)
	if err != nil {
		t.Fatalf("expected plugin for target, got: %v", err)
	}
	if found.Name() != "test-plugin" {
		t.Errorf("expected test-plugin, got %s", found.Name())
	}
}
