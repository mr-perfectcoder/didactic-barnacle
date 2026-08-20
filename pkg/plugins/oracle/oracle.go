package oracle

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

const PluginName = "oracle"

func init() {
	plugins.Register(NewPlugin(nil))
}

// Plugin implements domain.CrawlerPlugin for Oracle Cloud HCM / Taleo career sites.
type Plugin struct {
	client *http.Client
}

// NewPlugin creates a new Oracle crawler plugin instance.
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
	return strings.Contains(target.BaseURL, "oraclecloud.com") || strings.Contains(target.BaseURL, "taleo.net")
}

type oracleSearchResponse struct {
	Items []oracleJobItem `json:"items"`
	Count int             `json:"count"`
	Total int             `json:"totalResults"`
}

type oracleJobItem struct {
	ID                     string `json:"Id"`
	Title                  string `json:"Title"`
	PostingStatus          string `json:"PostingStatus"`
	PrimaryLocation        string `json:"PrimaryLocation"`
	ShortDescription       string `json:"ShortDescriptionStr"`
	ExternalQualifications string `json:"ExternalQualificationsStr"`
	ExternalDescription    string `json:"ExternalDescriptionStr"`
	PostedDate             string `json:"PostedDate"`
	JobSchedule            string `json:"JobSchedule"`
	Category               string `json:"Category"`
}

func (p *Plugin) Search(ctx context.Context, target domain.PortalTarget, query domain.SearchQuery) ([]domain.Job, error) {
	u, err := url.Parse(target.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse oracle url for %s: %w", target.Company, err)
	}

	searchKeyword := strings.Join(query.Keywords, " ")
	if searchKeyword == "" {
		searchKeyword = query.RawQuery
	}

	siteNumber := target.SiteName
	if siteNumber == "" {
		siteNumber = "CX_1" // default Oracle Cloud recruiting site number
	}

	// Standard Oracle HCM Cloud Career REST endpoint
	apiURL := fmt.Sprintf("https://%s/hcmRestApi/resources/latest/recruitingCEJobRequisitions", u.Host)
	reqURL, err := url.Parse(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse oracle endpoint url: %w", err)
	}

	q := reqURL.Query()
	q.Set("onlyData", "true")
	q.Set("finder", fmt.Sprintf("findReqs;siteNumber=%s,keyword=%s", siteNumber, url.QueryEscape(searchKeyword)))
	reqURL.RawQuery = q.Encode()

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to construct oracle request: %w", err)
	}

	httpReq.Header.Set("Accept", "application/json")

	resp, err := crawler.ResilientDo(ctx, p.client, httpReq)
	if err != nil {
		return nil, fmt.Errorf("oracle search failed (%s): %w", target.Company, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return nil, fmt.Errorf("oracle search returned %d (read error: %v)", resp.StatusCode, readErr)
		}
		return nil, fmt.Errorf("oracle search returned %d: %s", resp.StatusCode, string(respBytes))
	}

	var searchResp oracleSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return nil, fmt.Errorf("failed to decode oracle json response: %w", err)
	}

	var jobs []domain.Job
	for _, item := range searchResp.Items {
		desc := item.ShortDescription
		if item.ExternalDescription != "" {
			desc = item.ExternalDescription
		}

		applyURL := fmt.Sprintf("%s/job/%s", strings.TrimSuffix(target.BaseURL, "/"), item.ID)

		job := domain.Job{
			ID:             item.ID,
			Title:          item.Title,
			Company:        target.Company,
			Location:       item.PrimaryLocation,
			EmploymentType: item.JobSchedule,
			ApplyURL:       applyURL,
			PortalType:     PluginName,
			IsActive:       !strings.EqualFold(item.PostingStatus, "EXPIRED") && !strings.EqualFold(item.PostingStatus, "CLOSED"),
			Description:    cleanHTMLDescription(desc),
			CrawledAt:      time.Now(),
		}

		if item.PostedDate != "" {
			if t, err := time.Parse("2006-01-02T15:04:05.000Z", item.PostedDate); err == nil {
				job.PostedDate = &t
			}
		}

		jobs = append(jobs, job)
	}

	return jobs, nil
}

func (p *Plugin) FetchDetails(ctx context.Context, target domain.PortalTarget, job domain.Job) (*domain.Job, error) {
	return &job, nil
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
