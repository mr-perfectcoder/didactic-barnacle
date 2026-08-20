# 🚀 poc-hire: AI-Powered Job Crawler & Recruitment Intelligence Engine

> A modular, high-performance Go web crawler and recruitment intelligence platform powered by Multi-LLM AI (**Google Gemini**, **OpenAI GPT-4o**, and **Anthropic Claude 3.5/3.7**).

`poc-hire` enables candidates and technical recruiters to search, crawl, verify freshness, and score live job postings across top enterprise Applicant Tracking Systems (**Workday**, **Oracle Cloud HCM / Taleo**, **Greenhouse**, **Lever**, and **Generic Portals**) in real time.

---

## 🌟 Key Features & Capabilities

- **⚡ 1-Click Universal Startup**: Instant launch on **macOS**, **Linux**, and **Windows** with automated prerequisite verification, dependency resolution, and browser auto-launch.
- **🔌 Pluggable ATS Architecture**: Generic core with modular adapters for enterprise career boards.
  - **Workday**: Direct client-facing CXS JSON search API (`*.myworkdayjobs.com`).
  - **Oracle Cloud HCM / Taleo**: REST requisition and career site API integration.
  - **Greenhouse**: Open board API (`boards-api.greenhouse.io`).
  - **Lever**: Postings API (`api.lever.co`).
  - **Generic / Configurable**: Configurable scrapers for custom career boards.
- **🤖 Senior Technical Recruiter AI (Multi-LLM)**:
  - **Intent & Tech Stack Extraction**: Translates fuzzy queries (e.g., `"5 years MERN job"`, `"Staff Go Distributed Systems"`) into structured criteria (seniority, core stack, preferred tools, negative keywords).
  - **Freshness & Expiration Filter**: Discards closed or stale job postings.
  - **0–100% Fit Scoring**: Evaluates candidate fit, highlights matched skills vs. skill gaps, and generates strategic recruiter summaries.
  - **Pluggable LLM Support**: Switch between **Google Gemini**, **OpenAI**, and **Anthropic Claude** on the fly via UI or CLI.
- **📡 Real-Time SSE Streaming Dashboard**:
  - Live activity console streaming timestamped crawler progress.
  - Real-time incremental job card rendering as each position is scored.
  - 1-click export to executive **Markdown Reports** and structured **JSON**.
- **📦 Zero External Dependencies**: Single self-contained Go binary with an embedded web UI (`embed.FS`). No Node.js or npm required.

---

## ⚡ 1-Click Quick Start (For Teams)

### 1. Clone & Navigate to Repository
```bash
git clone https://github.com/mr-perfectcoder/didactic-barnacle.git
cd didactic-barnacle
```

### 2. Launch the Application

#### 🍎 On macOS & 🐧 Linux:
```bash
./start.sh
```
*(Or via `make ui`)*

#### 🪟 On Windows:
- **Command Prompt**: Double-click `start.bat` or run:
  ```cmd
  start.bat
  ```
- **PowerShell**:
  ```powershell
  .\start.ps1
  ```

> 💡 **What the script does automatically:**
> 1. Verifies that **Go** (1.20+) is installed.
> 2. Creates `.env` from `.env.example` if it doesn't already exist.
> 3. Resolves and downloads Go module dependencies (`go mod download`).
> 4. Checks if the server is already active on port `8080`.
> 5. Compiles the binary (`bin/poc-hire`).
> 6. Launches the Web UI server and **automatically opens your browser** at:
>    👉 **`http://localhost:8080`**

---

## ⚙️ Environment Configuration (`.env`)

Configure your preferred AI provider in `.env` (automatically copied from `.env.example` on first run):

```env
# AI Provider: gemini, openai, or claude (default: gemini)
AI_PROVIDER=gemini

# Google Gemini API Key (Default)
GEMINI_API_KEY=your_gemini_api_key_here
GEMINI_MODEL=gemini-2.5-flash

# OpenAI API Key (Optional)
OPENAI_API_KEY=your_openai_api_key_here
OPENAI_MODEL=gpt-4o

# Anthropic Claude API Key (Optional)
ANTHROPIC_API_KEY=your_anthropic_api_key_here
ANTHROPIC_MODEL=claude-3-5-sonnet-20241022
```

---

## 🌐 Web Dashboard Walkthrough

Once launched at **`http://localhost:8080`**:

1. **Select AI Engine**: Pick **Google Gemini**, **OpenAI**, or **Anthropic Claude** from the dropdown.
2. **Enter Job Prompt**: Enter any search query (e.g. `"5 years MERN job"`, `"Senior Backend Golang Engineer"`).
3. **Filter Companies (Optional)**: Click company tags (Adobe, Walmart, Nvidia, Stripe, etc.) to restrict your search, or leave unselected to crawl across all configured targets.
4. **Live Execution**: Click **"Launch Live SSE Crawl"** to watch the real-time activity feed:
   - **AI Intent Parsing**: Extracts core tech stack, seniority, and recruiter strategy.
   - **Concurrent Scanning**: Crawls Workday, Oracle, Greenhouse, and Lever portals in parallel.
   - **Live Job Cards**: Ranked job cards appear dynamically with match scores (`🌟 90%`), matched skills (`✓ React`, `✓ Node`), skill gaps (`✗ MongoDB`), and one-click direct application links.
5. **Export Reports**: Download formatted **Markdown** or **JSON** files with one click.

---

## 💻 CLI Usage & Commands

You can also run `poc-hire` in headless CLI mode for CI/CD pipelines, cron jobs, or terminal workflows:

### Basic Search (Crawls across all default companies & portals):
```bash
./bin/poc-hire -q "5 years MERN job"
```

### Switch AI Providers via CLI:
```bash
# Using OpenAI GPT-4o:
./bin/poc-hire -q "Senior Go Backend" --ai openai

# Using Anthropic Claude 3.5 Sonnet:
./bin/poc-hire -q "Staff React Engineer" --ai claude
```

### Search Specific Companies or Portals:
```bash
# Target specific companies:
./bin/poc-hire -q "5 years MERN job" -c adobe,walmart,stripe

# Target only Workday career portals:
./bin/poc-hire -q "Senior DevOps" -p workday
```

### Export Results to Markdown & JSON:
```bash
./bin/poc-hire -q "5 years MERN job" --md report.md --json results.json
```

### Inspect Configuration:
```bash
# List all registered ATS crawler plugins:
./bin/poc-hire --list-plugins

# List all configured company portal targets:
./bin/poc-hire --list-targets
```

---

## 📁 Project Architecture

```
poc-hire/
├── cmd/
│   └── poc-hire/
│       └── main.go                 # CLI entry point & server launcher
├── config/
│   └── targets.json                # Pre-configured enterprise company catalog
├── pkg/
│   ├── ai/
│   │   ├── factory.go              # Pluggable AI Service Factory
│   │   ├── gemini.go               # Google Gemini provider implementation
│   │   ├── openai.go               # OpenAI (GPT-4o) provider implementation
│   │   └── claude.go               # Anthropic Claude provider implementation
│   ├── config/
│   │   └── config.go               # Configuration loader & target filter
│   ├── crawler/
│   │   ├── orchestrator.go         # Worker pool, rate-limiter, SSE event streamer
│   │   └── httputil.go             # Resilient HTTP client with backoff & retry
│   ├── domain/
│   │   ├── job.go                  # Unified models (Job, ScoredJob, CrawlEvent)
│   │   ├── plugin.go               # CrawlerPlugin interface contract
│   │   └── ai.go                   # AIService interface contract
│   ├── exporter/
│   │   └── exporter.go             # Terminal table, JSON, and Markdown export
│   ├── plugins/
│   │   ├── registry.go             # Thread-safe plugin registry
│   │   ├── workday/workday.go      # Workday CXS search JSON API crawler
│   │   ├── oracle/oracle.go        # Oracle Cloud HCM / Taleo REST API crawler
│   │   ├── greenhouse/greenhouse.go# Greenhouse boards API crawler
│   │   ├── lever/lever.go          # Lever postings API crawler
│   │   └── generic/generic.go      # Generic configurable crawler
│   └── server/
│       ├── server.go               # HTTP REST & SSE streaming server
│       └── ui/
│           └── index.html          # Embedded modern web dashboard
├── start.sh                        # 1-Click Startup for macOS & Linux
├── start.bat                       # 1-Click Startup for Windows Command Prompt
├── start.ps1                       # 1-Click Startup for Windows PowerShell
├── Makefile                        # Make targets (build, test, ui, clean)
├── .env.example                    # Environment template
├── go.mod
└── README.md
```

---

## 🔌 Adding New Target Companies

You can add any company career page to [`config/targets.json`](file:///Users/ashishranjan/Project/poc-hire/config/targets.json) without modifying any Go code:

```json
[
  {
    "company": "Adobe",
    "portal_type": "workday",
    "base_url": "https://adobe.wd5.myworkdayjobs.com/external_experienced",
    "tenant": "adobe",
    "site_name": "external_experienced",
    "enabled": true
  },
  {
    "company": "Stripe",
    "portal_type": "greenhouse",
    "base_url": "https://boards.greenhouse.io/stripe",
    "tenant": "stripe",
    "enabled": true
  }
]
```

---

## 🧪 Testing & Verification

Run the comprehensive unit test suite across all modules:

```bash
# Run all unit tests
go test -v ./...

# Verify code formatting and linting
gofmt -s -w .
go vet ./...

# Build binary
go build -o bin/poc-hire ./cmd/poc-hire
```

---

## 🛡️ Security & Privacy
- API keys (`GEMINI_API_KEY`, `OPENAI_API_KEY`, `ANTHROPIC_API_KEY`) are read strictly from local `.env` or system environment variables.
- `.gitignore` ensures that `.env`, compiled binaries, and output artifacts are never committed to version control.

---

## 🤖 Developing with AI Coding Agents (Antigravity, Cursor, Claude Code)

`poc-hire` is designed from the ground up to be **AI-pair programming friendly**, with native configuration and skill files for major AI coding assistants.

```
┌──────────────────────────────────────────────────────────────────────────┐
│                   AI AGENT ECOSYSTEM IN POC-HIRE                         │
├───────────────────┬──────────────────────────────────────────────────────┤
│ 🔮 Antigravity    │ .agents/skills/* (Interactive 360° impact analyzer)  │
│ 🖱️ Cursor IDE     │ .cursorrules (Architecture, conventions & linter)    │
│ 🧠 Claude Code    │ CLAUDE.md (Terminal commands, testing & design rules)│
│ 📋 Project Rules  │ AGENTS.md & GEMINI.md (Core development guidelines)  │
└───────────────────┴──────────────────────────────────────────────────────┘
```

### 1. Google Antigravity & Agent Skills
Antigravity automatically discovers specialized skills in `.agents/skills/`:
- **`feature-change-impact-analyzer`**: Automatically engages with you to analyze architectural impact, rate limits, and risk matrices before making code changes.
- **`crawler-plugin-generator`**: Step-by-step assistant for adding new ATS plugins (e.g. Ashby, SmartRecruiters, Jobvite).
- **`recruiter-ai-evaluator`**: Prompts and tuning guides for candidate-job fit scoring logic.
- **`target-portal-manager`**: Audits and validates company targets in `config/targets.json`.

### 2. Cursor IDE
Open `poc-hire` in Cursor. The project includes [`.cursorrules`](file:///Users/ashishranjan/Project/poc-hire/.cursorrules) which automatically prompts Cursor to:
- Follow interface-driven design (`domain.CrawlerPlugin`, `domain.AIService`).
- Wrap all errors with `fmt.Errorf("failed to ...: %w", err)`.
- Use `crawler.ResilientDo` for HTTP calls.
- Enforce table-driven tests (`*_test.go`).

### 3. Claude Code
Run Claude Code CLI in the project directory:
```bash
claude
```
Claude Code automatically reads [`CLAUDE.md`](file:///Users/ashishranjan/Project/poc-hire/CLAUDE.md) for build commands, test routines, and strict architectural constraints.

---

## 👥 Contributing & Extending
To add a new ATS portal plugin:
1. Create `pkg/plugins/<name>/<name>.go` implementing `domain.CrawlerPlugin`.
2. Self-register the plugin in `init()` using `plugins.Register(NewPlugin(nil))`.
3. Add table-driven unit tests in `<name>_test.go`.
4. Import blank package `_ "poc-hire/pkg/plugins/<name>"` in `cmd/poc-hire/main.go`.

