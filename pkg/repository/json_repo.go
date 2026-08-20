package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"poc-hire/pkg/domain"
)

// JSONRepository implements domain.PortalRepository and domain.JobStorageRepository using JSON files.
type JSONRepository struct {
	mu          sync.RWMutex
	portalsFile string
	historyFile string
	targets     []domain.PortalTarget
}

// NewJSONRepository creates a new JSON-backed repository.
func NewJSONRepository(portalsFile, historyFile string) (*JSONRepository, error) {
	if portalsFile == "" {
		portalsFile = "data/portals.json"
	}
	if historyFile == "" {
		historyFile = "data/history.json"
	}

	repo := &JSONRepository{
		portalsFile: portalsFile,
		historyFile: historyFile,
		targets:     make([]domain.PortalTarget, 0),
	}

	if err := repo.loadPortals(); err != nil {
		return nil, fmt.Errorf("failed to load portals database: %w", err)
	}

	return repo, nil
}

func (r *JSONRepository) loadPortals() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if file exists, if not look in fallback paths
	targetPath := r.portalsFile
	paths := []string{targetPath, "config/targets.json", "../data/portals.json", "../config/targets.json"}

	var foundPath string
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			foundPath = p
			break
		}
	}

	if foundPath == "" {
		// Initialize with default targets if no file found
		r.targets = defaultInitialTargets()
		_ = r.savePortalsLocked()
		return nil
	}

	data, err := os.ReadFile(foundPath)
	if err != nil {
		return fmt.Errorf("unable to read portals file %s: %w", foundPath, err)
	}

	var targets []domain.PortalTarget
	if err := json.Unmarshal(data, &targets); err != nil {
		return fmt.Errorf("malformed JSON in portals file %s: %w", foundPath, err)
	}

	r.targets = targets
	return nil
}

func (r *JSONRepository) savePortalsLocked() error {
	dir := filepath.Dir(r.portalsFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	data, err := json.MarshalIndent(r.targets, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal portals: %w", err)
	}

	return os.WriteFile(r.portalsFile, data, 0644)
}

func (r *JSONRepository) ListAll(ctx context.Context) ([]domain.PortalTarget, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]domain.PortalTarget, len(r.targets))
	copy(list, r.targets)
	return list, nil
}

func (r *JSONRepository) GetByCompany(ctx context.Context, company string) (*domain.PortalTarget, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, t := range r.targets {
		if strings.EqualFold(t.Company, company) {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("portal target not found for company: %s", company)
}

func (r *JSONRepository) Filter(ctx context.Context, companies []string, portals []string) ([]domain.PortalTarget, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var filtered []domain.PortalTarget
	for _, t := range r.targets {
		if !t.Enabled {
			continue
		}

		if len(companies) > 0 {
			matched := false
			for _, c := range companies {
				c = strings.TrimSpace(c)
				if strings.EqualFold(t.Company, c) || strings.Contains(strings.ToLower(t.BaseURL), strings.ToLower(c)) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}

		if len(portals) > 0 {
			matched := false
			for _, p := range portals {
				if strings.EqualFold(t.PortalType, strings.TrimSpace(p)) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}

		filtered = append(filtered, t)
	}

	return filtered, nil
}

func (r *JSONRepository) AddTarget(ctx context.Context, target domain.PortalTarget) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	updated := false
	for i, t := range r.targets {
		if strings.EqualFold(t.Company, target.Company) {
			r.targets[i] = target
			updated = true
			break
		}
	}

	if !updated {
		r.targets = append(r.targets, target)
	}

	return r.savePortalsLocked()
}

func (r *JSONRepository) SaveAll(ctx context.Context, targets []domain.PortalTarget) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.targets = targets
	return r.savePortalsLocked()
}

type jobHistoryEntry struct {
	Query     string             `json:"query"`
	SavedAt   time.Time          `json:"saved_at"`
	JobsCount int                `json:"jobs_count"`
	Jobs      []domain.ScoredJob `json:"jobs"`
}

func (r *JSONRepository) SaveScoredJobs(ctx context.Context, query string, jobs []domain.ScoredJob) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var history []jobHistoryEntry
	if data, err := os.ReadFile(r.historyFile); err == nil {
		_ = json.Unmarshal(data, &history)
	}

	entry := jobHistoryEntry{
		Query:     query,
		SavedAt:   time.Now(),
		JobsCount: len(jobs),
		Jobs:      jobs,
	}

	history = append([]jobHistoryEntry{entry}, history...)
	if len(history) > 50 {
		history = history[:50]
	}

	dir := filepath.Dir(r.historyFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(history, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(r.historyFile, data, 0644)
}

func (r *JSONRepository) GetHistory(ctx context.Context, limit int) ([]domain.ScoredJob, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var history []jobHistoryEntry
	data, err := os.ReadFile(r.historyFile)
	if err != nil {
		return []domain.ScoredJob{}, nil
	}

	if err := json.Unmarshal(data, &history); err != nil {
		return nil, err
	}

	var results []domain.ScoredJob
	for _, h := range history {
		results = append(results, h.Jobs...)
		if limit > 0 && len(results) >= limit {
			return results[:limit], nil
		}
	}

	return results, nil
}

func defaultInitialTargets() []domain.PortalTarget {
	return []domain.PortalTarget{
		{
			Company:    "Nike",
			PortalType: "generic",
			BaseURL:    "https://careers.nike.com/jobs",
			SiteName:   "Nike Global Careers",
			Enabled:    true,
		},
		{
			Company:    "Jio Careers",
			PortalType: "generic",
			BaseURL:    "https://careers.jio.com/frmjobsearch.aspx",
			SiteName:   "Jio Career Opportunities",
			Enabled:    true,
		},
		{
			Company:    "Adobe",
			PortalType: "workday",
			BaseURL:    "https://adobe.wd5.myworkdayjobs.com/external_experienced",
			Tenant:     "adobe",
			SiteName:   "external_experienced",
			Enabled:    true,
		},
		{
			Company:    "Walmart",
			PortalType: "workday",
			BaseURL:    "https://walmart.wd5.myworkdayjobs.com/WalmartExternal",
			Tenant:     "walmart",
			SiteName:   "WalmartExternal",
			Enabled:    true,
		},
		{
			Company:    "Nvidia",
			PortalType: "workday",
			BaseURL:    "https://nvidia.wd5.myworkdayjobs.com/NVIDIAExternalCareerSite",
			Tenant:     "nvidia",
			SiteName:   "NVIDIAExternalCareerSite",
			Enabled:    true,
		},
		{
			Company:    "Salesforce",
			PortalType: "workday",
			BaseURL:    "https://salesforce.wd5.myworkdayjobs.com/External_Career_Site",
			Tenant:     "salesforce",
			SiteName:   "External_Career_Site",
			Enabled:    true,
		},
		{
			Company:    "Autodesk",
			PortalType: "workday",
			BaseURL:    "https://autodesk.wd1.myworkdayjobs.com/Ext",
			Tenant:     "autodesk",
			SiteName:   "Ext",
			Enabled:    true,
		},
		{
			Company:    "Stripe",
			PortalType: "greenhouse",
			BaseURL:    "https://boards.greenhouse.io/stripe",
			Tenant:     "stripe",
			Enabled:    true,
		},
		{
			Company:    "Figma",
			PortalType: "greenhouse",
			BaseURL:    "https://boards.greenhouse.io/figma",
			Tenant:     "figma",
			Enabled:    true,
		},
		{
			Company:    "Discord",
			PortalType: "greenhouse",
			BaseURL:    "https://boards.greenhouse.io/discord",
			Tenant:     "discord",
			Enabled:    true,
		},
		{
			Company:    "Netflix Games",
			PortalType: "lever",
			BaseURL:    "https://jobs.lever.co/netflix",
			Tenant:     "netflix",
			Enabled:    true,
		},
		{
			Company:    "Oracle Careers",
			PortalType: "oracle",
			BaseURL:    "https://eeho.fa.us2.oraclecloud.com/hcmUI/CandidateExperience/en/sites/CX_1",
			SiteName:   "CX_1",
			Enabled:    true,
		},
	}
}
