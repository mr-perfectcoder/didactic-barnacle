package workday

import (
	"bytes"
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

const PluginName = "workday"

func init() {
	plugins.Register(NewPlugin(nil))
}

// Plugin implements domain.CrawlerPlugin for Workday career portals.
type Plugin struct {
	client *http.Client
}

// NewPlugin creates a new Workday crawler plugin.
func NewPlugin(client *http.Client) *Plugin {
	if client == nil {
		client = &http.Client{
			Timeout: 20 * time.Second,
		}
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
	return strings.Contains(target.BaseURL, "myworkdayjobs.com")
}

// Workday search request & response models
type cxsSearchRequest struct {
	AppliedFacets map[string][]string `json:"appliedFacets"`
	Limit         int                 `json:"limit"`
	Offset        int                 `json:"offset"`
	SearchText    string              `json:"searchText"`
}

type cxsSearchResponse struct {
	Total       int              `json:"total"`
	JobPostings []cxsJobOverview `json:"jobPostings"`
}

type cxsJobOverview struct {
	Title         string   `json:"title"`
	ExternalPath  string   `json:"externalPath"`
	LocationsText string   `json:"locationsText"`
	PostedOn      string   `json:"postedOn"`
	BulletFields  []string `json:"bulletFields"`
}

type cxsJobDetailResponse struct {
	JobPostingInfo struct {
		ID             string `json:"id"`
		Title          string `json:"title"`
		JobDescription string `json:"jobDescription"`
		Location       string `json:"location"`
		StartDate      string `json:"startDate"`
		TimeType       string `json:"timeType"`
		JobReqID       string `json:"jobReqId"`
		ExternalURL    string `json:"externalUrl"`
	} `json:"jobPostingInfo"`
}

func (p *Plugin) Search(ctx context.Context, target domain.PortalTarget, query domain.SearchQuery) ([]domain.Job, error) {
	tenant, site, host, err := parseWorkdayURL(target)
	if err != nil {
		return nil, fmt.Errorf("failed to parse workday url for %s: %w", target.Company, err)
	}

	searchURL := fmt.Sprintf("https://%s/wday/cxs/%s/%s/jobs", host, tenant, site)

	searchKeyword := strings.Join(query.Keywords, " ")
	if searchKeyword == "" {
		searchKeyword = query.RawQuery
	}

	limit := query.Limit
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	reqBody := cxsSearchRequest{
		AppliedFacets: make(map[string][]string),
		Limit:         limit,
		Offset:        0,
		SearchText:    searchKeyword,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal workday search request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, searchURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to build workday search request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json, text/plain, */*")
	httpReq.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")

	resp, err := crawler.ResilientDo(ctx, p.client, httpReq)
	if err != nil {
		return nil, fmt.Errorf("workday search failed (%s): %w", target.Company, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return nil, fmt.Errorf("workday search returned status %d (unable to read response: %v)", resp.StatusCode, readErr)
		}

		// If 422, attempt fallback with empty searchText (browse all)
		if resp.StatusCode == http.StatusUnprocessableEntity && searchKeyword != "" {
			emptyBody, _ := json.Marshal(cxsSearchRequest{
				AppliedFacets: make(map[string][]string),
				Limit:         limit,
				Offset:        0,
				SearchText:    "",
			})
			retryReq, rErr := http.NewRequestWithContext(ctx, http.MethodPost, searchURL, bytes.NewReader(emptyBody))
			if rErr == nil {
				retryReq.Header.Set("Content-Type", "application/json")
				retryReq.Header.Set("Accept", "application/json, text/plain, */*")
				retryResp, rErr := crawler.ResilientDo(ctx, p.client, retryReq)
				if rErr == nil && retryResp.StatusCode == http.StatusOK {
					defer retryResp.Body.Close()
					var retrySearchResp cxsSearchResponse
					if err := json.NewDecoder(retryResp.Body).Decode(&retrySearchResp); err == nil {
						return p.mapJobPostings(target, host, tenant, site, retrySearchResp.JobPostings), nil
					}
				}
			}
		}

		return nil, fmt.Errorf("workday search returned status %d: %s", resp.StatusCode, string(respBytes))
	}

	var searchResp cxsSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return nil, fmt.Errorf("failed to decode workday json response: %w", err)
	}

	return p.mapJobPostings(target, host, tenant, site, searchResp.JobPostings), nil
}

func (p *Plugin) mapJobPostings(target domain.PortalTarget, host, tenant, site string, postings []cxsJobOverview) []domain.Job {
	var jobs []domain.Job
	for _, item := range postings {
		fullApplyURL := fmt.Sprintf("https://%s/%s/%s%s", host, tenant, site, item.ExternalPath)
		if strings.HasPrefix(item.ExternalPath, "http") {
			fullApplyURL = item.ExternalPath
		}

		job := domain.Job{
			ID:           item.ExternalPath,
			Title:        item.Title,
			Company:      target.Company,
			Location:     item.LocationsText,
			ApplyURL:     fullApplyURL,
			PortalType:   PluginName,
			PortalTenant: tenant,
			IsActive:     true,
			CrawledAt:    time.Now(),
			Description:  strings.Join(item.BulletFields, " | "),
			Metadata: map[string]string{
				"posted_on":     item.PostedOn,
				"external_path": item.ExternalPath,
				"host":          host,
				"site":          site,
			},
		}

		jobs = append(jobs, job)
	}

	return jobs
}

func (p *Plugin) FetchDetails(ctx context.Context, target domain.PortalTarget, job domain.Job) (*domain.Job, error) {
	tenant, site, host, err := parseWorkdayURL(target)
	if err != nil {
		return &job, fmt.Errorf("failed to parse workday url for details (%s): %w", target.Company, err)
	}

	extPath := job.Metadata["external_path"]
	if extPath == "" {
		extPath = job.ID
	}
	extPath = strings.TrimPrefix(extPath, "/job")
	extPath = strings.TrimPrefix(extPath, "/")

	detailURL := fmt.Sprintf("https://%s/wday/cxs/%s/%s/job/%s", host, tenant, site, extPath)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, detailURL, nil)
	if err != nil {
		return &job, fmt.Errorf("failed to build detail request: %w", err)
	}

	httpReq.Header.Set("Accept", "application/json")

	resp, err := crawler.ResilientDo(ctx, p.client, httpReq)
	if err != nil {
		return &job, fmt.Errorf("workday detail fetch failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		job.IsActive = false
		return &job, nil
	}

	if resp.StatusCode != http.StatusOK {
		return &job, nil
	}

	var detailResp cxsJobDetailResponse
	if err := json.NewDecoder(resp.Body).Decode(&detailResp); err != nil {
		return &job, fmt.Errorf("failed to decode workday detail json: %w", err)
	}

	info := detailResp.JobPostingInfo
	if info.Title != "" {
		job.Title = info.Title
	}
	if info.JobDescription != "" {
		job.Description = cleanHTMLDescription(info.JobDescription)
	}
	if info.Location != "" {
		job.Location = info.Location
	}
	if info.TimeType != "" {
		job.EmploymentType = info.TimeType
	}
	if info.ExternalURL != "" {
		job.ApplyURL = info.ExternalURL
	}
	if info.StartDate != "" {
		if t, err := time.Parse("2006-01-02", info.StartDate); err == nil {
			job.PostedDate = &t
		}
	}

	return &job, nil
}

func parseWorkdayURL(target domain.PortalTarget) (tenant, site, host string, err error) {
	if target.Tenant != "" && target.SiteName != "" && target.BaseURL != "" {
		u, err := url.Parse(target.BaseURL)
		if err == nil && u.Host != "" {
			return target.Tenant, target.SiteName, u.Host, nil
		}
	}

	u, err := url.Parse(target.BaseURL)
	if err != nil {
		return "", "", "", fmt.Errorf("invalid workday base url %q: %w", target.BaseURL, err)
	}

	host = u.Host
	if host == "" {
		host = target.BaseURL
	}

	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	tenant = target.Tenant
	site = target.SiteName

	if tenant == "" && strings.Contains(host, ".") {
		tenant = strings.Split(host, ".")[0]
	}

	if site == "" && len(parts) >= 1 && parts[0] != "" {
		site = parts[0]
	}
	if site == "" {
		site = tenant
	}

	return tenant, site, host, nil
}

func cleanHTMLDescription(raw string) string {
	return crawler.SanitizeHTML(raw)
}
