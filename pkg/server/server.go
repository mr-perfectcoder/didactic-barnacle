package server

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"poc-hire/pkg/ai"
	"poc-hire/pkg/config"
	"poc-hire/pkg/crawler"
	"poc-hire/pkg/domain"
	"poc-hire/pkg/plugins"
)

//go:embed ui/*
var uiFS embed.FS

// Server hosts the embedded Web UI and REST API.
type Server struct {
	cfg      *config.Config
	registry *plugins.Registry
	httpSrv  *http.Server
	port     int
}

// NewServer creates a new Web UI and API server.
func NewServer(cfg *config.Config, registry *plugins.Registry, port int) *Server {
	if port <= 0 {
		port = 8080
	}
	if registry == nil {
		registry = plugins.DefaultRegistry()
	}

	return &Server{
		cfg:      cfg,
		registry: registry,
		port:     port,
	}
}

// Start launches the HTTP server and blocks until context cancellation or error.
func (s *Server) Start(ctx context.Context) error {
	mux := http.NewServeMux()

	// Static UI assets
	uiContent, err := fs.Sub(uiFS, "ui")
	if err != nil {
		return fmt.Errorf("failed to load embedded ui assets: %w", err)
	}
	fileServer := http.FileServer(http.FS(uiContent))
	mux.Handle("/", fileServer)

	// REST & SSE API Endpoints
	mux.HandleFunc("/api/targets", s.handleTargets)
	mux.HandleFunc("/api/plugins", s.handlePlugins)
	mux.HandleFunc("/api/crawl", s.handleCrawl)
	mux.HandleFunc("/api/crawl/stream", s.handleCrawlStream)

	s.httpSrv = &http.Server{
		Addr:         fmt.Sprintf(":%d", s.port),
		Handler:      corsMiddleware(mux),
		ReadTimeout:  120 * time.Second,
		WriteTimeout: 180 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.httpSrv.Shutdown(shutdownCtx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	log.Printf("🌐 poc-hire Web Dashboard running at http://localhost:%d", s.port)
	if err := s.httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("http server listen error: %w", err)
	}

	return nil
}

func (s *Server) handleTargets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, s.cfg.Targets)
}

func (s *Server) handlePlugins(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, s.registry.List())
}

type crawlRequestPayload struct {
	Query          string   `json:"query"`
	AIProvider     string   `json:"ai_provider"`
	APIKey         string   `json:"api_key"`
	Model          string   `json:"model"`
	Companies      []string `json:"companies"`
	Portals        []string `json:"portals"`
	ExcludeExpired bool     `json:"exclude_expired"`
}

func (s *Server) handleCrawl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req crawlRequestPayload
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("failed to read body: %v", err))
		return
	}
	defer r.Body.Close()

	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid json payload: %v", err))
		return
	}

	if strings.TrimSpace(req.Query) == "" {
		writeError(w, http.StatusBadRequest, "query cannot be empty")
		return
	}

	orchestrator, targets, searchQuery, err := s.prepareCrawl(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	result, err := orchestrator.Run(r.Context(), req.Query, targets, searchQuery)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("crawl failed: %v", err))
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// handleCrawlStream handles Server-Sent Events (SSE) streaming real-time crawl updates.
func (s *Server) handleCrawlStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	// Parse query params from GET request
	query := r.URL.Query().Get("query")
	if strings.TrimSpace(query) == "" {
		http.Error(w, "query parameter is required", http.StatusBadRequest)
		return
	}

	provider := r.URL.Query().Get("ai_provider")
	apiKey := r.URL.Query().Get("api_key")
	model := r.URL.Query().Get("model")

	var companies []string
	if comps := r.URL.Query().Get("companies"); comps != "" {
		companies = strings.Split(comps, ",")
	}

	var portals []string
	if ports := r.URL.Query().Get("portals"); ports != "" {
		portals = strings.Split(ports, ",")
	}

	reqPayload := crawlRequestPayload{
		Query:          query,
		AIProvider:     provider,
		APIKey:         apiKey,
		Model:          model,
		Companies:      companies,
		Portals:        portals,
		ExcludeExpired: true,
	}

	orchestrator, targets, searchQuery, err := s.prepareCrawl(reqPayload)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Set SSE Headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	eventChan := make(chan domain.CrawlEvent, 100)
	ctx := r.Context()

	// Launch crawl in background
	go func() {
		defer close(eventChan)
		_, _ = orchestrator.RunWithEvents(ctx, query, targets, searchQuery, eventChan)
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case evt, ok := <-eventChan:
			if !ok {
				return
			}
			data, err := json.Marshal(evt)
			if err == nil {
				fmt.Fprintf(w, "data: %s\n\n", data)
				flusher.Flush()
			}
		}
	}
}

func (s *Server) prepareCrawl(req crawlRequestPayload) (*crawler.Orchestrator, []domain.PortalTarget, domain.SearchQuery, error) {
	provider := req.AIProvider
	if provider == "" {
		provider = s.cfg.AIProvider
	}
	if provider == "" {
		provider = "gemini"
	}

	apiKey := req.APIKey
	model := req.Model
	if apiKey == "" || model == "" {
		cfgProvider, cfgKey, cfgModel := s.cfg.GetActiveAIConfig()
		if strings.EqualFold(provider, cfgProvider) {
			if apiKey == "" {
				apiKey = cfgKey
			}
			if model == "" {
				model = cfgModel
			}
		}
	}

	aiService, err := ai.NewAIService(provider, apiKey, model)
	if err != nil {
		return nil, nil, domain.SearchQuery{}, fmt.Errorf("failed to initialize AI provider %s: %w", provider, err)
	}

	targets := s.cfg.FilterTargets(req.Companies, req.Portals)
	if len(targets) == 0 {
		return nil, nil, domain.SearchQuery{}, fmt.Errorf("no matching target portals found for selected filters")
	}

	orchestrator := crawler.NewOrchestrator(s.registry, aiService, s.cfg.Concurrency)
	searchQuery := domain.SearchQuery{
		RawQuery:       req.Query,
		ExcludeExpired: req.ExcludeExpired,
		Limit:          20,
	}

	return orchestrator, targets, searchQuery, nil
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("writeJSON error: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
