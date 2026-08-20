package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"poc-hire/pkg/config"
	"poc-hire/pkg/plugins"
)

func TestHandleTargets(t *testing.T) {
	cfg := config.DefaultConfig()
	reg := plugins.DefaultRegistry()
	srv := NewServer(cfg, reg, 8080)

	req := httptest.NewRequest(http.MethodGet, "/api/targets", nil)
	w := httptest.NewRecorder()

	srv.handleTargets(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var targets []interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &targets); err != nil {
		t.Fatalf("failed to unmarshal targets: %v", err)
	}

	if len(targets) == 0 {
		t.Errorf("expected non-empty targets list")
	}
}

func TestHandlePlugins(t *testing.T) {
	cfg := config.DefaultConfig()
	reg := plugins.DefaultRegistry()
	srv := NewServer(cfg, reg, 8080)

	req := httptest.NewRequest(http.MethodGet, "/api/plugins", nil)
	w := httptest.NewRecorder()

	srv.handlePlugins(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestHandleCrawlValidation(t *testing.T) {
	cfg := config.DefaultConfig()
	reg := plugins.DefaultRegistry()
	srv := NewServer(cfg, reg, 8080)

	// Empty query test
	payload := []byte(`{"query": ""}`)
	req := httptest.NewRequest(http.MethodPost, "/api/crawl", bytes.NewReader(payload))
	w := httptest.NewRecorder()

	srv.handleCrawl(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for empty query, got %d", w.Code)
	}
}
