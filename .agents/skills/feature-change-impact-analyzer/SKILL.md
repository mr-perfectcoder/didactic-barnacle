---
name: feature-change-impact-analyzer
description: >-
  Use this skill whenever the user requests a new feature, enhancement, architectural refactoring, or code change in the poc-hire codebase. It guides an interactive discovery and comprehensive impact analysis workflow before writing code.
alwaysApply: true
---

# Feature & Change Impact Analyzer (Interactive Architecture & Risk Discovery)

This skill governs the interactive discovery, requirement clarification, and comprehensive impact analysis protocol when adding new features or modifying code in `poc-hire`.

---

## 🎯 Purpose & Core Principles

Before modifying any source code for a new feature or architectural change, the agent must:
1. **Engage Interactively with the User**: Elicit requirements, clarify ambiguous specifications, probe edge cases, and define exact expectations.
2. **Conduct a 360° Impact Assessment**: Systematically evaluate how the change affects architecture, concurrency, performance, plugins, security, backward compatibility, and testing.
3. **Present Transparent Tradeoffs & Alternatives**: Provide the user with design options, potential risks, and a clear verification strategy before starting implementation.

---

## 🧭 Step-by-Step Workflow

### Phase 1: Interactive Requirement & Intent Elicitation

When the user requests a feature or code change (e.g., adding a new job board, integrating a resume parser, modifying scoring algorithms, or introducing a database):

1. **Clarify Objectives & Scope**:
   - What is the primary user goal and expected output format?
   - Is this an immediate MVP requirement or part of a larger staged rollout?
   - What are the input sources (CLI flags, environment variables, config files, direct user prompts, resume files)?

2. **Probe Technical Constraints & Edge Cases**:
   - Rate limits, authentication requirements (API keys vs session cookies vs public endpoints).
   - Network resilience, retries, timeout tolerances, and failure modes.
   - Concurrency bounds and scaling expectations.

---

### Phase 2: Comprehensive 360° Impact Analysis

Evaluate and document the impact across all 7 core dimensions of `poc-hire`:

```
┌─────────────────────────────────────────────────────────────┐
│                 360° CHANGE IMPACT MATRIX                   │
├─────────────────────────┬───────────────────────────────────┤
│ 1. Architecture & Domain│ Decoupling, interfaces, contracts │
│ 2. Plugin Ecosystem     │ Compatibility with existing ATS   │
│ 3. AI / LLM Layer       │ Prompt drift, schema, tokens, cost│
│ 4. Concurrency & Perf   │ Worker pools, mutexes, rate limits│
│ 5. Security & Secrets   │ Keys in .env, PII, sanitization   │
│ 6. User Experience/CLI  │ Flags, output formats, defaults   │
│ 7. Test Footprint       │ Table-driven tests, mocks, suites │
└─────────────────────────┴───────────────────────────────────┘
```

#### 1. Architectural & Domain Impact (`pkg/domain`)
- Does the change require modifications to [`pkg/domain/job.go`](file:///Users/ashishranjan/Project/poc-hire/pkg/domain/job.go), [`pkg/domain/plugin.go`](file:///Users/ashishranjan/Project/poc-hire/pkg/domain/plugin.go), or [`pkg/domain/ai.go`](file:///Users/ashishranjan/Project/poc-hire/pkg/domain/ai.go)?
- Does it maintain strict decoupling between domain, crawler, plugins, exporter, and AI services?

#### 2. Plugin Ecosystem & Registry Impact (`pkg/plugins`)
- Does it alter the `CrawlerPlugin` interface or break existing plugins (`workday`, `oracle`, `greenhouse`, `lever`, `generic`)?
- Does registration remain thread-safe in `pkg/plugins/registry.go` using `init()` self-registration?

#### 3. AI / LLM Layer Impact (`pkg/ai`)
- How does the change affect prompt templates, token usage, latency, and costs across providers (`gemini`, `openai`, `claude`)?
- Does it maintain deterministic structured JSON schemas with fallback heuristics when API keys are absent?

#### 4. Concurrency, Performance & Networking Impact (`pkg/crawler`)
- How will the worker pool (`pkg/crawler/orchestrator.go`) handle load, rate limits, and network backoff (`ResilientDo`)?
- Are all goroutines bounded, contexts propagated, response bodies closed (`defer resp.Body.Close()`), and memory leaks prevented?

#### 5. Security & Secret Management Impact
- Are all credentials, tokens, and keys isolated in `.env` (guarded by `.gitignore`) or secure CLI flags?
- Is any candidate PII (names, emails, phone numbers from resumes) sanitized and stored safely?

#### 6. User Experience & CLI Impact (`cmd/poc-hire`, `pkg/exporter`)
- Are new CLI flags intuitive with clear defaults and backward-compatible behavior?
- How are results rendered in terminal tables, JSON exports, and Markdown reports?

#### 7. Testing & Quality Verification Impact
- What table-driven unit tests (`*_test.go`) must be added or updated?
- Does the entire test suite pass with 100% success rate: `go test -v ./...`?

---

### Phase 3: Interactive Presentation & Review

Present the findings to the user using the following structured template before executing changes:

```markdown
### 🔍 Feature & Impact Summary

1. **Feature Scope & Goal**: [Brief description of what will be built]
2. **Architectural Decisions**: [Design choices, interfaces to implement]
3. **Impact & Risk Matrix**:
   - **Domain / Models**: [Impact on structs / interfaces]
   - **Plugins / Crawler**: [Impact on existing crawlers / targets]
   - **AI Providers**: [Impact on Gemini / OpenAI / Claude prompts]
   - **Performance / Security**: [Rate limits, secrets, memory]
4. **Proposed Implementation Plan**: [Step 1, Step 2, Step 3...]
5. **Verification & Testing Plan**: [Unit tests, live crawler tests, build commands]
```

Ask the user for confirmation or feedback on specific design choices before writing code.
