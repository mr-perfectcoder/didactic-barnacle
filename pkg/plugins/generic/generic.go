package generic

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"poc-hire/pkg/crawler"
	"poc-hire/pkg/domain"
	"poc-hire/pkg/plugins"
)

const PluginName = "generic"

func init() {
	plugins.Register(NewPlugin(nil))
}

// Plugin implements domain.CrawlerPlugin for generic company career sites.
type Plugin struct {
	client *http.Client
}

// NewPlugin creates a new Generic crawler plugin instance.
func NewPlugin(client *http.Client) *Plugin {
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	return &Plugin{client: client}
}

func (p *Plugin) Name() string {
	return PluginName
}

func (p *Plugin) Supports(target domain.PortalTarget) bool {
	return strings.EqualFold(target.PortalType, PluginName)
}

func (p *Plugin) Search(ctx context.Context, target domain.PortalTarget, query domain.SearchQuery) ([]domain.Job, error) {
	searchKeyword := strings.Join(query.Keywords, "+")
	if searchKeyword == "" {
		searchKeyword = url.QueryEscape(query.RawQuery)
	}

	searchURL := target.BaseURL
	if strings.Contains(searchURL, "?") {
		searchURL += "&q=" + searchKeyword
	} else {
		searchURL += "?q=" + searchKeyword
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, searchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create generic request: %w", err)
	}

	for k, v := range target.CustomHeaders {
		httpReq.Header.Set(k, v)
	}

	resp, err := crawler.ResilientDo(ctx, p.client, httpReq)
	if err != nil {
		return nil, fmt.Errorf("generic fetch failed (%s): %w", target.Company, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return nil, fmt.Errorf("generic portal returned status %d (read error: %v)", resp.StatusCode, readErr)
		}
		return nil, fmt.Errorf("generic portal returned status %d: %s", resp.StatusCode, string(respBytes))
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read generic response body: %w", err)
	}

	job := domain.Job{
		ID:          fmt.Sprintf("gen_%d", time.Now().UnixNano()),
		Title:       fmt.Sprintf("%s - %s", target.Company, query.RawQuery),
		Company:     target.Company,
		ApplyURL:    searchURL,
		PortalType:  PluginName,
		IsActive:    true,
		Description: cleanText(string(bodyBytes)),
		CrawledAt:   time.Now(),
	}

	return []domain.Job{job}, nil
}

func (p *Plugin) FetchDetails(ctx context.Context, target domain.PortalTarget, job domain.Job) (*domain.Job, error) {
	return &job, nil
}

func cleanText(raw string) string {
	if len(raw) > 2000 {
		return raw[:2000] + "..."
	}
	return raw
}
