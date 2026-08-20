package headless

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"poc-hire/pkg/crawler"
	"poc-hire/pkg/domain"
	"poc-hire/pkg/plugins"
)

func init() {
	plugins.Register(NewPlugin(nil))
}

// HeadlessPlugin implements domain.CrawlerPlugin using Headless Chrome (chromedp) with resilient HTTP fallback.
type HeadlessPlugin struct {
	httpClient *http.Client
}

// NewPlugin creates a new Headless crawler plugin.
func NewPlugin(client *http.Client) *HeadlessPlugin {
	if client == nil {
		client = &http.Client{
			Timeout: 20 * time.Second,
		}
	}
	return &HeadlessPlugin{
		httpClient: client,
	}
}

func (p *HeadlessPlugin) Name() string {
	return "headless"
}

func (p *HeadlessPlugin) Supports(target domain.PortalTarget) bool {
	return strings.EqualFold(target.PortalType, "headless") || strings.EqualFold(target.PortalType, "csr")
}

// Search attempts headless rendering of the target URL, extracts rendered DOM text, and structures job listings.
func (p *HeadlessPlugin) Search(ctx context.Context, target domain.PortalTarget, query domain.SearchQuery) ([]domain.Job, error) {
	searchURL := target.BaseURL
	if len(query.Keywords) > 0 {
		q := url.QueryEscape(strings.Join(query.Keywords, " "))
		if strings.Contains(searchURL, "?") {
			searchURL = fmt.Sprintf("%s&q=%s", searchURL, q)
		} else {
			searchURL = fmt.Sprintf("%s?q=%s", searchURL, q)
		}
	}

	// 1. Attempt Headless Chrome rendering with chromedp
	htmlContent, err := p.renderWithChromedp(ctx, searchURL)
	if err != nil {
		log.Printf("⚠️ Headless Chrome unavailable (%v). Falling back to resilient HTTP fetch for %s...", err, target.Company)
		htmlContent, err = p.fetchWithHTTP(ctx, searchURL)
		if err != nil {
			return nil, fmt.Errorf("both headless and HTTP extraction failed for %s: %w", target.Company, err)
		}
	}

	// 2. Sanitize and extract clean semantic text
	cleanText := crawler.SanitizeHTML(htmlContent)
	if len(cleanText) < 50 {
		return []domain.Job{}, nil
	}

	// 3. Extract job links & structure listings
	jobs := p.extractJobsFromRenderedContent(target, searchURL, htmlContent, cleanText, query)
	return jobs, nil
}

func (p *HeadlessPlugin) FetchDetails(ctx context.Context, target domain.PortalTarget, job domain.Job) (*domain.Job, error) {
	if job.ApplyURL == "" {
		return &job, nil
	}

	htmlContent, err := p.renderWithChromedp(ctx, job.ApplyURL)
	if err != nil {
		htmlContent, err = p.fetchWithHTTP(ctx, job.ApplyURL)
		if err != nil {
			return &job, nil
		}
	}

	job.Description = crawler.SanitizeHTML(htmlContent)
	return &job, nil
}

func (p *HeadlessPlugin) renderWithChromedp(parentCtx context.Context, targetURL string) (string, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-web-security", true),
		chromedp.UserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"),
	)

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(parentCtx, opts...)
	defer cancelAlloc()

	ctx, cancelCtx := chromedp.NewContext(allocCtx)
	defer cancelCtx()

	// 15-second rendering timeout
	renderCtx, cancelRender := context.WithTimeout(ctx, 15*time.Second)
	defer cancelRender()

	var htmlContent string
	err := chromedp.Run(renderCtx,
		chromedp.Navigate(targetURL),
		// Wait for document to load
		chromedp.Sleep(2*time.Second),
		// Click explore/search buttons if present
		chromedp.ActionFunc(func(c context.Context) error {
			// Best-effort clicks for buttons like "Explore Jobs", "Search", "Accept Cookies"
			_ = chromedp.Click(`button:has-text("Accept"), button:has-text("Explore"), button:has-text("Search")`, chromedp.ByQuery).Do(c)
			return nil
		}),
		chromedp.OuterHTML("html", &htmlContent, chromedp.ByQuery),
	)

	if err != nil {
		return "", err
	}
	return htmlContent, nil
}

func (p *HeadlessPlugin) fetchWithHTTP(ctx context.Context, targetURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := crawler.ResilientDo(ctx, p.httpClient, req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(bodyBytes), nil
}

var jobLinkRegex = regexp.MustCompile(`(?i)<a[^>]+href=["']([^"']*(?:job|career|position|requisition|posting)[^"']*)["'][^>]*>(.*?)</a>`)

func (p *HeadlessPlugin) extractJobsFromRenderedContent(target domain.PortalTarget, pageURL, rawHTML, cleanText string, query domain.SearchQuery) []domain.Job {
	var jobs []domain.Job
	seenURLs := make(map[string]bool)

	// Extract candidate anchor tags that contain job links
	matches := jobLinkRegex.FindAllStringSubmatch(rawHTML, -1)
	parsedBase, _ := url.Parse(pageURL)

	for _, m := range matches {
		if len(m) < 3 {
			continue
		}
		rawHref := strings.TrimSpace(m[1])
		rawTitle := crawler.SanitizeHTML(m[2])

		if len(rawTitle) < 4 || len(rawTitle) > 120 || strings.Contains(strings.ToLower(rawTitle), "cookie") {
			continue
		}

		fullURL := rawHref
		if parsedBase != nil {
			if u, err := parsedBase.Parse(rawHref); err == nil {
				fullURL = u.String()
			}
		}

		if seenURLs[fullURL] {
			continue
		}
		seenURLs[fullURL] = true

		now := time.Now()
		jobs = append(jobs, domain.Job{
			ID:          fmt.Sprintf("headless_%d", len(jobs)+1),
			Title:       rawTitle,
			Company:     target.Company,
			Location:    "Not Specified / Remote",
			ApplyURL:    fullURL,
			PortalType:  "headless",
			Description: cleanText,
			IsActive:    true,
			PostedDate:  &now,
		})

		if len(jobs) >= 15 {
			break
		}
	}

	// Fallback if no specific links found: create a single consolidated position from page content
	if len(jobs) == 0 && len(cleanText) > 100 {
		firstLine := strings.Split(cleanText, "\n")[0]
		if len(firstLine) > 80 {
			firstLine = firstLine[:80] + "..."
		}
		now := time.Now()
		jobs = append(jobs, domain.Job{
			ID:          fmt.Sprintf("%s_listing", strings.ToLower(target.Company)),
			Title:       fmt.Sprintf("%s Careers Opening", target.Company),
			Company:     target.Company,
			ApplyURL:    pageURL,
			PortalType:  "headless",
			Description: cleanText,
			IsActive:    true,
			PostedDate:  &now,
		})
	}

	return jobs
}
