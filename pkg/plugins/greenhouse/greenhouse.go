package greenhouse

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"poc-hire/pkg/crawler"
	"poc-hire/pkg/domain"
	"poc-hire/pkg/plugins"
)

const PluginName = "greenhouse"

func init() {
	plugins.Register(NewPlugin(nil))
}

// Plugin implements domain.CrawlerPlugin for Greenhouse job boards.
type Plugin struct {
	client *http.Client
}

// NewPlugin creates a new Greenhouse crawler plugin instance.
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
	return strings.Contains(target.BaseURL, "greenhouse.io")
}

type ghJobsResponse struct {
	Jobs []ghJob `json:"jobs"`
}

type ghJob struct {
	ID          int64          `json:"id"`
	Title       string         `json:"title"`
	AbsoluteURL string         `json:"absolute_url"`
	Location    ghLocation     `json:"location"`
	UpdatedAt   string         `json:"updated_at"`
	Content     string         `json:"content"`
	Departments []ghDepartment `json:"departments"`
}

type ghLocation struct {
	Name string `json:"name"`
}

type ghDepartment struct {
	Name string `json:"name"`
}

func (p *Plugin) Search(ctx context.Context, target domain.PortalTarget, query domain.SearchQuery) ([]domain.Job, error) {
	boardToken := target.Tenant
	if boardToken == "" {
		boardToken = extractBoardToken(target.BaseURL)
	}

	apiURL := fmt.Sprintf("https://boards-api.greenhouse.io/v1/boards/%s/jobs?content=true", boardToken)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to construct greenhouse request: %w", err)
	}

	httpReq.Header.Set("Accept", "application/json")

	resp, err := crawler.ResilientDo(ctx, p.client, httpReq)
	if err != nil {
		return nil, fmt.Errorf("greenhouse fetch error (%s): %w", target.Company, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return nil, fmt.Errorf("greenhouse returned status %d (read error: %v)", resp.StatusCode, readErr)
		}
		return nil, fmt.Errorf("greenhouse returned status %d: %s", resp.StatusCode, string(respBytes))
	}

	var ghResp ghJobsResponse
	if err := json.NewDecoder(resp.Body).Decode(&ghResp); err != nil {
		return nil, fmt.Errorf("failed to decode greenhouse json: %w", err)
	}

	searchKeywords := query.Keywords
	if len(searchKeywords) == 0 && query.RawQuery != "" {
		searchKeywords = strings.Fields(query.RawQuery)
	}

	var matched []domain.Job
	for _, item := range ghResp.Jobs {
		desc := cleanHTMLDescription(item.Content)
		fullText := strings.ToLower(item.Title + " " + desc + " " + item.Location.Name)

		// Check if matches keywords
		matches := true
		for _, kw := range searchKeywords {
			if !strings.Contains(fullText, strings.ToLower(kw)) {
				matches = false
				break
			}
		}

		if !matches && len(searchKeywords) > 0 {
			// If not strict match on all keywords, check title match
			titleMatches := false
			for _, kw := range searchKeywords {
				if strings.Contains(strings.ToLower(item.Title), strings.ToLower(kw)) {
					titleMatches = true
					break
				}
			}
			if !titleMatches {
				continue
			}
		}

		job := domain.Job{
			ID:          strconv.FormatInt(item.ID, 10),
			Title:       item.Title,
			Company:     target.Company,
			Location:    item.Location.Name,
			ApplyURL:    item.AbsoluteURL,
			PortalType:  PluginName,
			IsActive:    true,
			Description: desc,
			CrawledAt:   time.Now(),
		}

		if len(item.Departments) > 0 {
			job.Department = item.Departments[0].Name
		}

		if item.UpdatedAt != "" {
			if t, err := time.Parse(time.RFC3339, item.UpdatedAt); err == nil {
				job.PostedDate = &t
			}
		}

		matched = append(matched, job)
	}

	return matched, nil
}

func (p *Plugin) FetchDetails(ctx context.Context, target domain.PortalTarget, job domain.Job) (*domain.Job, error) {
	return &job, nil
}

func extractBoardToken(rawURL string) string {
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

func cleanHTMLDescription(raw string) string {
	replacer := strings.NewReplacer(
		"<br>", "\n",
		"<br/>", "\n",
		"<br />", "\n",
		"</p>", "\n\n",
		"</li>", "\n",
		"&nbsp;", " ",
		"&amp;", "&",
		"&lt;", "<",
		"&gt;", ">",
		"&quot;", "\"",
		"&#39;", "'",
	)
	s := replacer.Replace(raw)

	var b strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}
