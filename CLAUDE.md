# Claude Code Guidelines: poc-hire

## Project Overview
`poc-hire` is a modular, high-performance Go web crawler and recruitment intelligence platform powered by Multi-LLM AI (Google Gemini, OpenAI GPT-4o, Anthropic Claude).

## Build & Test Commands
```bash
# Run all unit tests
go test -v ./...

# Build binary
go build -o bin/poc-hire ./cmd/poc-hire

# Launch Web UI with live SSE
./start.sh   # or: ./bin/poc-hire --ui --port 8080

# Verify format and lint
gofmt -s -w .
go vet ./...
```

## Architectural Guidelines
- **Clean Architecture**: Domain models (`pkg/domain`), orchestration (`pkg/crawler`), configuration (`pkg/config`), plugins (`pkg/plugins`), exporter (`pkg/exporter`), and AI services (`pkg/ai`) are strictly decoupled.
- **Interface-Driven Design**:
  - All ATS crawlers must implement `domain.CrawlerPlugin`.
  - All LLM providers must implement `domain.AIService`.
- **Self-Registration**: Plugins register via `plugins.Register()` inside `init()`.
- **Error Handling**: Never discard errors silently. Wrap with context: `fmt.Errorf("failed to ...: %w", err)`.
- **Context Propagation**: Accept `ctx context.Context` as the first argument in all network and AI routines.
- **Resilience**: Use `crawler.ResilientDo` for exponential backoff and retry on transient HTTP errors (429, 5xx).
