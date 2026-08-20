package lever

import (
	"context"
	"encoding/json"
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

const PluginName = "lever"

func init() {
	plugins.Register(NewPlugin(nil))
}

// Plugin implements domain.CrawlerPlugin for Lever postings.
type Plugin struct {
	client *http.Client
}

// NewPlugin creates a new Lever crawler plugin instance.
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
	if strings.EqualFold(target.PortalType, PluginName) {
		return true
	}
	return strings.Contains(target.BaseURL, "lever.co")
}

type leverPosting struct {
	ID          string            `json:"id"`
	Text        string            `json:"text"`
	HostedURL   string            `json:"hostedUrl"`
	ApplyURL    string            `json:"applyUrl"`
	CreatedAt   int64             `json:"createdAt"`
	Description string            `json:"descriptionPlain"`
	Categories  map[string]string `json:"categories"`
}

func (p *Plugin) Search(ctx context.Context, target domain.PortalTarget, query domain.SearchQuery) ([]domain.Job, error) {
	site := target.Tenant
	if site == "" {
		site = extractSiteName(target.BaseURL)
	}

	apiURL := fmt.Sprintf("https://api.lever.co/v0/postings/%s?mode=json", site)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to construct lever request: %w", err)
	}

	httpReq.Header.Set("Accept", "application/json")

	resp, err := crawler.ResilientDo(ctx, p.client, httpReq)
	if err != nil {
		return nil, fmt.Errorf("lever fetch error (%s): %w", target.Company, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return nil, fmt.Errorf("lever returned status %d (read error: %v)", resp.StatusCode, readErr)
		}
		return nil, fmt.Errorf("lever returned status %d: %s", resp.StatusCode, string(respBytes))
	}

	var postings []leverPosting
	if err := json.NewDecoder(resp.Body).Decode(&postings); err != nil {
		return nil, fmt.Errorf("failed to decode lever json: %w", err)
	}

	searchKeywords := query.Keywords
	if len(searchKeywords) == 0 && query.RawQuery != "" {
		searchKeywords = strings.Fields(query.RawQuery)
	}

	var matched []domain.Job
	for _, item := range postings {
		fullText := strings.ToLower(item.Text + " " + item.Description + " " + item.Categories["location"])

		matches := true
		for _, kw := range searchKeywords {
			if !strings.Contains(fullText, strings.ToLower(kw)) {
				matches = false
				break
			}
		}

		if !matches && len(searchKeywords) > 0 {
			titleMatches := false
			for _, kw := range searchKeywords {
				if strings.Contains(strings.ToLower(item.Text), strings.ToLower(kw)) {
					titleMatches = true
					break
				}
			}
			if !titleMatches {
				continue
			}
		}

		applyURL := item.ApplyURL
		if applyURL == "" {
			applyURL = item.HostedURL
		}

		job := domain.Job{
			ID:          item.ID,
			Title:       item.Text,
			Company:     target.Company,
			Location:    item.Categories["location"],
			Department:  item.Categories["department"],
			ApplyURL:    applyURL,
			PortalType:  PluginName,
			IsActive:    true,
			Description: item.Description,
			CrawledAt:   time.Now(),
		}

		if item.CreatedAt > 0 {
			t := time.UnixMilli(item.CreatedAt)
			job.PostedDate = &t
		}

		matched = append(matched, job)
	}

	return matched, nil
}

func (p *Plugin) FetchDetails(ctx context.Context, target domain.PortalTarget, job domain.Job) (*domain.Job, error) {
	return &job, nil
}

func extractSiteName(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return strings.Trim(rawURL, "/")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) > 0 && parts[0] != "" {
		return parts[len(parts)-1]
	}
	return u.Host
}
