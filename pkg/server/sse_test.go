package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"poc-hire/pkg/config"
	"poc-hire/pkg/domain"
	"poc-hire/pkg/plugins"
)

type mockSSEPlugin struct{}

func (m *mockSSEPlugin) Name() string                             { return "mock_sse" }
func (m *mockSSEPlugin) Supports(target domain.PortalTarget) bool { return true }
func (m *mockSSEPlugin) Search(ctx context.Context, target domain.PortalTarget, query domain.SearchQuery) ([]domain.Job, error) {
	return []domain.Job{
		{ID: "sse-1", Title: "Streamed Job", Company: target.Company, ApplyURL: "https://example.com/1"},
	}, nil
}
func (m *mockSSEPlugin) FetchDetails(ctx context.Context, target domain.PortalTarget, job domain.Job) (*domain.Job, error) {
	return &job, nil
}

func TestHandleCrawlStream(t *testing.T) {
	cfg := config.DefaultConfig()
	reg := &plugins.Registry{}
	reg.Register(&mockSSEPlugin{})
	srv := NewServer(cfg, reg, 8080)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/api/crawl/stream?query=Golang&ai_provider=gemini", nil).WithContext(ctx)
	w := httptest.NewRecorder()

	srv.handleCrawlStream(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200 for SSE, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if !strings.Contains(contentType, "text/event-stream") {
		t.Errorf("expected text/event-stream content type, got %s", contentType)
	}

	bodyStr := w.Body.String()
	if !strings.Contains(bodyStr, "data:") {
		t.Errorf("expected data: SSE frames, got %s", bodyStr)
	}
}
