package domain

import (
	"time"
)

// Job represents a standardized job posting across any job portal.
type Job struct {
	ID              string            `json:"id"`
	Title           string            `json:"title"`
	Company         string            `json:"company"`
	Location        string            `json:"location"`
	RemoteType      string            `json:"remote_type,omitempty"`      // Remote, Hybrid, Onsite
	EmploymentType  string            `json:"employment_type,omitempty"`  // Full-time, Contract, etc.
	ExperienceLevel string            `json:"experience_level,omitempty"` // Senior, Mid, 5+ yrs
	Description     string            `json:"description"`
	PostedDate      *time.Time        `json:"posted_date,omitempty"`
	ExpirationDate  *time.Time        `json:"expiration_date,omitempty"`
	IsActive        bool              `json:"is_active"`
	ApplyURL        string            `json:"apply_url"`
	PortalType      string            `json:"portal_type"` // workday, oracle, greenhouse, lever, generic
	PortalTenant    string            `json:"portal_tenant,omitempty"`
	Department      string            `json:"department,omitempty"`
	Skills          []string          `json:"skills,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`
	CrawledAt       time.Time         `json:"crawled_at"`
}

// SearchQuery contains user-provided or AI-refined search criteria.
type SearchQuery struct {
	RawQuery        string   `json:"raw_query"`
	Keywords        []string `json:"keywords"`
	ExperienceYears int      `json:"experience_years,omitempty"`
	Location        string   `json:"location,omitempty"`
	RemoteOnly      bool     `json:"remote_only,omitempty"`
	TargetCompanies []string `json:"target_companies,omitempty"`
	TargetPortals   []string `json:"target_portals,omitempty"`
	ExcludeExpired  bool     `json:"exclude_expired"`
	Limit           int      `json:"limit,omitempty"`
}

// SearchCriteria is the structured output extracted by Gemini from user prompts.
type SearchCriteria struct {
	OriginalPrompt   string   `json:"original_prompt"`
	RoleTitle        string   `json:"role_title"`
	ExperienceYears  int      `json:"experience_years"`
	CoreSkills       []string `json:"core_skills"`
	PreferredSkills  []string `json:"preferred_skills"`
	NegativeKeywords []string `json:"negative_keywords"`
	Location         string   `json:"location"`
	SearchKeywords   []string `json:"search_keywords"`
	RecruiterNotes   string   `json:"recruiter_notes"`
}

// ScoredJob contains the original Job along with AI-evaluated Senior Recruiter fit.
type ScoredJob struct {
	Job               Job      `json:"job"`
	MatchScore        int      `json:"match_score"`      // 0 to 100
	ExperienceMatch   string   `json:"experience_match"` // "Strong Fit", "Moderate", "Overqualified", "Underqualified"
	MatchedSkills     []string `json:"matched_skills"`
	MissingSkills     []string `json:"missing_skills"`
	RecruiterSummary  string   `json:"recruiter_summary"`
	IsExpiredOrClosed bool     `json:"is_expired_or_closed"`
	Recommendation    string   `json:"recommendation"` // "HIGHLY_RECOMMENDED", "APPLY", "CONSIDER", "SKIP"
}

// PortalTarget defines a specific company portal endpoint.
type PortalTarget struct {
	Company       string            `json:"company"`
	PortalType    string            `json:"portal_type"` // workday, oracle, greenhouse, lever, generic
	BaseURL       string            `json:"base_url"`
	Tenant        string            `json:"tenant,omitempty"`
	SiteName      string            `json:"site_name,omitempty"`
	CustomHeaders map[string]string `json:"custom_headers,omitempty"`
	Enabled       bool              `json:"enabled"`
}

// CrawlEventType defines types of real-time SSE events.
type CrawlEventType string

const (
	EventLog       CrawlEventType = "log"
	EventStage     CrawlEventType = "stage"
	EventCriteria  CrawlEventType = "criteria"
	EventJobFound  CrawlEventType = "job_found"
	EventJobScored CrawlEventType = "job_scored"
	EventComplete  CrawlEventType = "complete"
	EventError     CrawlEventType = "error"
)

// CrawlEvent represents a live streaming event sent over SSE.
type CrawlEvent struct {
	Type        CrawlEventType  `json:"type"`
	Stage       string          `json:"stage,omitempty"`
	Message     string          `json:"message,omitempty"`
	Criteria    *SearchCriteria `json:"criteria,omitempty"`
	Job         *Job            `json:"job,omitempty"`
	ScoredJob   *ScoredJob      `json:"scored_job,omitempty"`
	TotalFound  int             `json:"total_found,omitempty"`
	TotalScored int             `json:"total_scored,omitempty"`
	ProgressPct int             `json:"progress_pct,omitempty"`
	Timestamp   time.Time       `json:"timestamp"`
}
