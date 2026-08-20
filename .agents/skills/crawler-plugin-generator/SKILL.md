---
name: crawler-plugin-generator
description: >-
  Use this skill when adding or extending career portal crawler plugins (e.g., Workday, Greenhouse, Lever, Ashby, Oracle Taleo, SmartRecruiters, Jobvite) in the poc-hire codebase.
alwaysApply: true
---

# Crawler Plugin Generator & Development Guide

This skill provides step-by-step instructions for implementing, testing, and registering new ATS (Applicant Tracking System) crawler plugins in `poc-hire`.

---

## Plugin Architecture Overview

All crawler plugins reside in `pkg/plugins/<plugin_name>/` and must implement the [`domain.CrawlerPlugin`](file:///Users/ashishranjan/Project/poc-hire/pkg/domain/plugin.go) interface:

```go
type CrawlerPlugin interface {
    Name() string
    SupportedPortals() []string
    Crawl(ctx context.Context, target TargetConfig, query SearchQuery) ([]Job, error)
}
```

---

## Step-by-Step Implementation

### Step 1: Create the Plugin Package
Create a new directory under `pkg/plugins/`:
```bash
pkg/plugins/<portal_name>/<portal_name>.go
pkg/plugins/<portal_name>/<portal_name>_test.go
```

### Step 2: Implement the Interface
1. Define the plugin struct:
   ```go
   package portalname

   import (
       "context"
       "net/http"
       "time"
       "poc-hire/pkg/domain"
       "poc-hire/pkg/plugins"
   )

   type Plugin struct {
       client *http.Client
   }

   func New() *Plugin {
       return &Plugin{
           client: &http.Client{
               Timeout: 15 * time.Second,
           },
       }
   }
   ```
2. Implement `Name()` and `SupportedPortals()`:
   ```go
   func (p *Plugin) Name() string {
       return "portalname"
   }

   func (p *Plugin) SupportedPortals() []string {
       return []string{"portalname"}
   }
   ```
3. Implement `Crawl(...)`:
   - Accept `ctx context.Context`, `target domain.TargetConfig`, and `query domain.SearchQuery`.
   - Propagate context in HTTP requests (`http.NewRequestWithContext`).
   - Set standard headers: `User-Agent: poc-hire-crawler/1.0`.
   - Always close response bodies: `defer resp.Body.Close()`.
   - Transform API responses or HTML into `[]domain.Job`.
   - Include error context with `fmt.Errorf("failed to ...: %w", err)`.

### Step 3: Self-Registration
Register the plugin instance in `init()`:
```go
func init() {
    plugins.Register(New())
}
```
Import the package with a blank identifier in [`cmd/poc-hire/main.go`](file:///Users/ashishranjan/Project/poc-hire/cmd/poc-hire/main.go) if needed:
```go
_ "poc-hire/pkg/plugins/<portal_name>"
```

### Step 4: Write Comprehensive Unit Tests
Create `<portal_name>_test.go` with mock HTTP servers or sample JSON payloads using `httptest.Server`.

### Step 5: Add Target Configs
Add company test targets in [`config/targets.json`](file:///Users/ashishranjan/Project/poc-hire/config/targets.json):
```json
{
  "company": "CompanyName",
  "portal_type": "portalname",
  "base_url": "https://careers.company.com/api",
  "site_name": "Careers",
  "enabled": true
}
```

### Step 6: Verify and Build
```bash
go test -v ./pkg/plugins/...
go build -o bin/poc-hire ./cmd/poc-hire
./bin/poc-hire --list-plugins
```
