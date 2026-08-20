package domain

import (
	"context"
)

// CrawlerPlugin is the contract that any job portal adapter must implement.
type CrawlerPlugin interface {
	// Name returns the identifier of the plugin (e.g., "workday", "oracle", "greenhouse").
	Name() string

	// Supports checks if this plugin can handle the given target portal or URL.
	Supports(target PortalTarget) bool

	// Search queries the portal for job listings matching the query.
	Search(ctx context.Context, target PortalTarget, query SearchQuery) ([]Job, error)

	// FetchDetails fetches the full description and detailed metadata for a specific job.
	FetchDetails(ctx context.Context, target PortalTarget, job Job) (*Job, error)
}
