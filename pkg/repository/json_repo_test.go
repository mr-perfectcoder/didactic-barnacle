package repository

import (
	"context"
	"path/filepath"
	"testing"

	"poc-hire/pkg/domain"
)

func TestJSONRepository(t *testing.T) {
	tmpDir := t.TempDir()
	portalsFile := filepath.Join(tmpDir, "portals.json")
	historyFile := filepath.Join(tmpDir, "history.json")

	repo, err := NewJSONRepository(portalsFile, historyFile)
	if err != nil {
		t.Fatalf("failed to create JSON repository: %v", err)
	}

	ctx := context.Background()

	// 1. List default targets
	all, err := repo.ListAll(ctx)
	if err != nil {
		t.Fatalf("ListAll failed: %v", err)
	}
	if len(all) == 0 {
		t.Errorf("expected initial targets, got 0")
	}

	// 2. Filter Nike & Jio
	nikeJio, err := repo.Filter(ctx, []string{"Nike", "Jio Careers"}, nil)
	if err != nil {
		t.Fatalf("Filter failed: %v", err)
	}
	if len(nikeJio) != 2 {
		t.Errorf("expected 2 targets for Nike & Jio, got %d", len(nikeJio))
	}

	// 3. Add custom target
	custom := domain.PortalTarget{
		Company:    "CustomCorp",
		PortalType: "workday",
		BaseURL:    "https://customcorp.wd1.myworkdayjobs.com/careers",
		Enabled:    true,
	}
	if err := repo.AddTarget(ctx, custom); err != nil {
		t.Fatalf("AddTarget failed: %v", err)
	}

	found, err := repo.GetByCompany(ctx, "CustomCorp")
	if err != nil {
		t.Fatalf("GetByCompany failed: %v", err)
	}
	if found.Company != "CustomCorp" {
		t.Errorf("expected CustomCorp, got %s", found.Company)
	}

	// 4. Save and load scored jobs history
	scored := []domain.ScoredJob{
		{
			Job: domain.Job{
				ID:      "1",
				Title:   "MERN Developer",
				Company: "Nike",
			},
			MatchScore: 92,
		},
	}
	if err := repo.SaveScoredJobs(ctx, "MERN", scored); err != nil {
		t.Fatalf("SaveScoredJobs failed: %v", err)
	}

	hist, err := repo.GetHistory(ctx, 10)
	if err != nil {
		t.Fatalf("GetHistory failed: %v", err)
	}
	if len(hist) != 1 {
		t.Errorf("expected 1 history entry, got %d", len(hist))
	}
	if hist[0].Job.Company != "Nike" {
		t.Errorf("expected Nike job in history, got %s", hist[0].Job.Company)
	}
}
