package headless

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"

	"poc-hire/pkg/domain"
)

func TestHeadlessSupports(t *testing.T) {
	p := NewPlugin(nil)

	if !p.Supports(domain.PortalTarget{PortalType: "headless"}) {
		t.Errorf("expected headless type to be supported")
	}
	if !p.Supports(domain.PortalTarget{PortalType: "csr"}) {
		t.Errorf("expected csr type to be supported")
	}
	if p.Supports(domain.PortalTarget{PortalType: "greenhouse"}) {
		t.Errorf("expected greenhouse not to be directly matched")
	}
}

type roundTripFunc func(req *http.Request) *http.Response

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req), nil
}

func TestHeadlessExtraction(t *testing.T) {
	sampleHTML := `
		<!DOCTYPE html>
		<html>
		<head><title>Careers</title></head>
		<body>
			<nav><a href="/">Home</a></nav>
			<h1>Nike Career Opportunities</h1>
			<div class="job-list">
				<a href="https://careers.nike.com/jobs/R-12345">Senior Backend Engineer (Go/MERN)</a>
				<p>Location: Beaverton, OR / Remote</p>
			</div>
			<footer>Cookie Policy</footer>
		</body>
		</html>
	`

	mockClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) *http.Response {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(sampleHTML)),
				Header:     make(http.Header),
			}
		}),
	}

	p := NewPlugin(mockClient)
	target := domain.PortalTarget{
		Company:    "Nike",
		PortalType: "headless",
		BaseURL:    "https://careers.nike.com/jobs",
		Enabled:    true,
	}

	// Test HTML fetch
	htmlContent, err := p.fetchWithHTTP(context.Background(), target.BaseURL)
	if err != nil {
		t.Fatalf("fetchWithHTTP failed: %v", err)
	}

	cleanText := "Senior Backend Engineer (Go/MERN)\nLocation: Beaverton, OR / Remote"
	jobs := p.extractJobsFromRenderedContent(target, target.BaseURL, htmlContent, cleanText, domain.SearchQuery{})

	if len(jobs) == 0 {
		t.Fatalf("expected at least 1 job extracted, got 0")
	}

	if jobs[0].Company != "Nike" {
		t.Errorf("expected company Nike, got %s", jobs[0].Company)
	}

	if jobs[0].Title != "Senior Backend Engineer (Go/MERN)" {
		t.Errorf("expected parsed job title, got %s", jobs[0].Title)
	}
}
