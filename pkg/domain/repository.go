package domain

import "context"

// PortalRepository defines the persistence contract for company career portal targets.
// Implementing this interface allows swapping storage backends (JSON, SQLite, PostgreSQL, MongoDB).
type PortalRepository interface {
	// ListAll returns all configured portal targets.
	ListAll(ctx context.Context) ([]PortalTarget, error)

	// GetByCompany retrieves a target by company name.
	GetByCompany(ctx context.Context, company string) (*PortalTarget, error)

	// Filter returns active targets filtered by company names and/or portal types.
	Filter(ctx context.Context, companies []string, portals []string) ([]PortalTarget, error)

	// AddTarget adds or updates a portal target in storage.
	AddTarget(ctx context.Context, target PortalTarget) error

	// SaveAll persists a batch of targets to the underlying store.
	SaveAll(ctx context.Context, targets []PortalTarget) error
}

// JobStorageRepository defines the persistence contract for crawled and scored job results.
type JobStorageRepository interface {
	// SaveScoredJobs stores a batch of scored job listings.
	SaveScoredJobs(ctx context.Context, query string, jobs []ScoredJob) error

	// GetHistory retrieves previously evaluated jobs.
	GetHistory(ctx context.Context, limit int) ([]ScoredJob, error)
}
