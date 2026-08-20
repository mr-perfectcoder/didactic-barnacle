package exporter

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"poc-hire/pkg/crawler"
	"poc-hire/pkg/domain"
)

func TestPrintTable(t *testing.T) {
	result := &crawler.CrawlResult{
		Criteria: &domain.SearchCriteria{
			OriginalPrompt:  "5 years MERN job",
			RoleTitle:       "Senior Fullstack Engineer",
			ExperienceYears: 5,
			CoreSkills:      []string{"React", "Node.js", "MongoDB"},
		},
		TotalCrawled: 1,
		ActiveJobs:   1,
		Duration:     100 * time.Millisecond,
		ScoredJobs: []domain.ScoredJob{
			{
				Job: domain.Job{
					ID:         "123",
					Title:      "Fullstack Developer",
					Company:    "Stripe",
					PortalType: "greenhouse",
					ApplyURL:   "https://stripe.com/jobs/123",
				},
				MatchScore:       85,
				ExperienceMatch:  "Strong Fit",
				MatchedSkills:    []string{"React", "Node.js"},
				MissingSkills:    []string{"MongoDB"},
				RecruiterSummary: "Great match for the tech stack.",
				Recommendation:   "HIGHLY_RECOMMENDED",
			},
		},
	}

	var buf bytes.Buffer
	PrintTable(&buf, result)

	output := buf.String()
	if output == "" {
		t.Fatalf("expected formatted table output, got empty string")
	}
}

func TestExportJSONAndMarkdown(t *testing.T) {
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "test.json")
	mdPath := filepath.Join(tmpDir, "test.md")

	result := &crawler.CrawlResult{
		Criteria: &domain.SearchCriteria{
			OriginalPrompt: "Go Engineer",
			RoleTitle:      "Backend Engineer",
		},
		TotalCrawled: 1,
		ScoredJobs: []domain.ScoredJob{
			{
				Job: domain.Job{
					Title:      "Go Dev",
					Company:    "Acme",
					PortalType: "workday",
					ApplyURL:   "https://example.com/apply",
				},
				MatchScore: 90,
			},
		},
	}

	if err := ExportJSON(jsonPath, result); err != nil {
		t.Fatalf("ExportJSON failed: %v", err)
	}

	if _, err := os.Stat(jsonPath); err != nil {
		t.Errorf("JSON file was not created: %v", err)
	}

	if err := ExportMarkdown(mdPath, result); err != nil {
		t.Fatalf("ExportMarkdown failed: %v", err)
	}

	if _, err := os.Stat(mdPath); err != nil {
		t.Errorf("Markdown file was not created: %v", err)
	}
}
