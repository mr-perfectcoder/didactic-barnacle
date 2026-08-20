# Project Rules & Development Guidelines: poc-hire

## 1. Project Overview & Architecture Principles
`poc-hire` is a modular, high-performance Go web crawler and recruitment intelligence engine powered by Google Gemini AI.

### Architectural Rules:
- **Clean Architecture & Decoupling**: Keep domain models (`pkg/domain`), orchestration (`pkg/crawler`), configuration (`pkg/config`), plugins (`pkg/plugins`), exporter (`pkg/exporter`), and AI services (`pkg/ai`) strictly decoupled.
- **Interface-Driven Design**: All crawler extensions must implement the `domain.CrawlerPlugin` interface.
- **Plugin Registration**: Plugins must self-register with `plugins.Register()` during `init()` or explicit registration routines in thread-safe registries.
- **Stateless & Concurrent**: Crawlers, orchestrators, and AI evaluators must be thread-safe, utilizing worker pools, rate-limiting, and `sync.WaitGroup` / mutexes appropriately.

---

## 2. Go Coding Standards & Best Practices
- **Go Version & Tooling**: Write idiomatic Go code compatible with the current module specification. Always format with `gofmt` and verify with `go vet`.
- **Error Handling**:
  - Never discard errors silently (`_ = err` is strictly prohibited unless explicitly documented).
  - Wrap errors with informative context using `fmt.Errorf("failed to ...: %w", err)`.
  - Prefer typed error definitions or sentinel errors where callers need discrimination.
- **Context Propagation**:
  - Always accept and propagate `context.Context` as the first parameter for all network, crawler, and AI operations.
  - Honor cancellation signals (`ctx.Done()`) to gracefully terminate goroutines and prevent leaks.
- **Concurrency & Resource Management**:
  - Avoid unbounded goroutine spawning; use worker pools and rate limiters.
  - Always close response bodies (`defer resp.Body.Close()`) and release file handles.
  - Use channels with appropriate buffering and clear ownership for closing.

---

## 3. Web Crawling & Networking Rules
- **Respectful Crawling**:
  - Respect robots conventions, rate limits, and endpoint throttling.
  - Use custom, descriptive User-Agent headers and configurable HTTP request timeouts.
- **Resilience**:
  - Implement exponential backoff / retry logic for transient network failures (429, 502, 503, 504).
  - Handle JSON parsing edge cases, malformed HTML, and unexpected schema changes defensively.
- **Portal Targets**:
  - Portal configurations must live in `config/targets.json` with clear validation rules.
  - Do not hardcode company-specific endpoint URLs inside the core crawler engine.

---

## 4. AI & Gemini Integration Rules
- **Role & Persona**: The AI model functions as a **Senior Technical Recruiter & Talent Architect**.
- **Deterministic & Structured Outputs**:
  - AI extraction, query parsing, and fit scoring must enforce structured JSON output schemas.
  - Validate and sanitize model responses; implement fallback parsers or repair mechanisms for non-conforming responses.
- **Security & Secret Management**:
  - NEVER hardcode API keys, secrets, or tokens in source code or commits.
  - Read `GEMINI_API_KEY` from environment variables, `.env` (via `.env.example` template), or secure CLI flags.
  - Keep `.env` strictly untracked in version control.

---

## 5. CLI & Exporter Standards
- **User Experience**:
  - CLI flags must provide concise, descriptive help strings.
  - Provide meaningful exit codes (0 for success, non-zero for fatal errors).
- **Export Formats**:
  - Support clean terminal tables, structured JSON, and Recruiter Markdown reports.
  - Keep output formatting logic centralized in `pkg/exporter`.

---

## 6. Testing & Quality Verification Rules
- **Unit Tests**:
  - Write unit tests for all parser logic, plugin handlers, configuration loaders, and exporters (`*_test.go`).
  - Use table-driven tests for comprehensive input/output validation.
- **Verification Routine**:
  - Every modification must be validated by running:
    ```bash
    go test -v ./...
    go build -o bin/poc-hire ./cmd/poc-hire
    ```
  - Ensure zero compilation errors, zero lint warnings, and 100% test pass rate.
