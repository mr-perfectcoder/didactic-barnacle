---
name: target-portal-manager
description: >-
  Use this skill when adding, auditing, or validating enterprise career portal target endpoints in config/targets.json for poc-hire.
alwaysApply: true
---

# Target Portal Manager & Audit Guide

This skill provides procedures for researching, formatting, and verifying enterprise career portal targets in `config/targets.json`.

---

## Target Configuration Schema

Each company entry in `config/targets.json` must follow this structure:

```json
{
  "company": "Company Name",
  "portal_type": "workday | greenhouse | lever | oracle | generic",
  "base_url": "https://example.wd5.myworkdayjobs.com/Careers",
  "tenant": "example",
  "site_name": "Careers",
  "enabled": true
}
```

### Supported Portal Types & Key Fields:
1. **Workday** (`portal_type: "workday"`):
   - `base_url`: Root careers URL (e.g. `https://adobe.wd5.myworkdayjobs.com/external_experienced`)
   - `tenant`: Workday tenant name (e.g. `adobe`)
   - `site_name`: Workday career site name (e.g. `external_experienced`)
2. **Greenhouse** (`portal_type: "greenhouse"`):
   - `base_url`: `https://boards-api.greenhouse.io/v1/boards/{board_token}/jobs`
   - `tenant`: Board token
3. **Lever** (`portal_type: "lever"`):
   - `base_url`: `https://api.lever.co/v0/postings/{site_name}`
   - `site_name`: Lever company slug
4. **Oracle Taleo / Cloud HCM** (`portal_type: "oracle"`):
   - `base_url`: REST endpoint for candidate requisition list
5. **Generic Scraper** (`portal_type: "generic"`):
   - `base_url`: Direct career search page

---

## Validation & Testing Workflow

### Step 1: Add or Update `config/targets.json`
Edit [`config/targets.json`](file:///Users/ashishranjan/Project/poc-hire/config/targets.json) with valid URLs.

### Step 2: Validate Target Loading
Run CLI list targets command:
```bash
./bin/poc-hire --list-targets
```

### Step 3: Run Live Single-Target Probe
Verify that the target responds and parses jobs correctly:
```bash
./bin/poc-hire -q "Software" -c "<company_name>"
```

### Step 4: Run Config Unit Tests
```bash
go test -v ./pkg/config/...
```
