package config

import (
	"encoding/json"
	"os"
	"strings"

	"poc-hire/pkg/domain"
)

type Config struct {
	AIProvider   string                `json:"ai_provider"` // gemini, openai, claude
	GeminiAPIKey string                `json:"gemini_api_key"`
	GeminiModel  string                `json:"gemini_model"`
	OpenAIAPIKey string                `json:"openai_api_key"`
	OpenAIModel  string                `json:"openai_model"`
	ClaudeAPIKey string                `json:"claude_api_key"`
	ClaudeModel  string                `json:"claude_model"`
	Concurrency  int                   `json:"concurrency"`
	TimeoutSec   int                   `json:"timeout_sec"`
	Targets      []domain.PortalTarget `json:"targets"`
}

func DefaultConfig() *Config {
	return &Config{
		AIProvider:  "gemini",
		GeminiModel: "gemini-2.5-flash",
		OpenAIModel: "gpt-4o",
		ClaudeModel: "claude-3-5-sonnet-20241022",
		Concurrency: 5,
		TimeoutSec:  20,
		Targets:     DefaultTargets(),
	}
}

func LoadConfig(targetsFilePath string) (*Config, error) {
	loadDotEnv()
	cfg := DefaultConfig()

	// Load AI Provider and Keys from environment
	if p := os.Getenv("AI_PROVIDER"); p != "" {
		cfg.AIProvider = p
	}
	if key := os.Getenv("GEMINI_API_KEY"); key != "" {
		cfg.GeminiAPIKey = key
	}
	if model := os.Getenv("GEMINI_MODEL"); model != "" {
		cfg.GeminiModel = model
	}
	if key := os.Getenv("OPENAI_API_KEY"); key != "" {
		cfg.OpenAIAPIKey = key
	}
	if model := os.Getenv("OPENAI_MODEL"); model != "" {
		cfg.OpenAIModel = model
	}
	if key := os.Getenv("ANTHROPIC_API_KEY"); key != "" {
		cfg.ClaudeAPIKey = key
	} else if key := os.Getenv("CLAUDE_API_KEY"); key != "" {
		cfg.ClaudeAPIKey = key
	}
	if model := os.Getenv("ANTHROPIC_MODEL"); model != "" {
		cfg.ClaudeModel = model
	} else if model := os.Getenv("CLAUDE_MODEL"); model != "" {
		cfg.ClaudeModel = model
	}

	if targetsFilePath == "" {
		// Look for data/portals.json or config/targets.json
		paths := []string{"data/portals.json", "config/targets.json", "../data/portals.json", "../config/targets.json"}
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				targetsFilePath = p
				break
			}
		}
	}

	if targetsFilePath != "" {
		if data, err := os.ReadFile(targetsFilePath); err == nil {
			var targets []domain.PortalTarget
			if err := json.Unmarshal(data, &targets); err == nil && len(targets) > 0 {
				cfg.Targets = targets
			}
		}
	}

	return cfg, nil
}

// GetActiveAIConfig returns the provider, key, and model according to the configured provider.
func (c *Config) GetActiveAIConfig() (provider string, apiKey string, model string) {
	provider = strings.ToLower(strings.TrimSpace(c.AIProvider))
	if provider == "" {
		provider = "gemini"
	}

	switch provider {
	case "openai", "chatgpt":
		return "openai", c.OpenAIAPIKey, c.OpenAIModel
	case "claude", "anthropic":
		return "claude", c.ClaudeAPIKey, c.ClaudeModel
	default:
		return "gemini", c.GeminiAPIKey, c.GeminiModel
	}
}

func (c *Config) FilterTargets(companies []string, portals []string) []domain.PortalTarget {
	var filtered []domain.PortalTarget

	for _, t := range c.Targets {
		if !t.Enabled {
			continue
		}

		if len(companies) > 0 {
			companyMatched := false
			for _, comp := range companies {
				if strings.EqualFold(strings.TrimSpace(comp), t.Company) ||
					strings.Contains(strings.ToLower(t.BaseURL), strings.ToLower(strings.TrimSpace(comp))) {
					companyMatched = true
					break
				}
			}
			if !companyMatched {
				continue
			}
		}

		if len(portals) > 0 {
			portalMatched := false
			for _, port := range portals {
				if strings.EqualFold(strings.TrimSpace(port), t.PortalType) {
					portalMatched = true
					break
				}
			}
			if !portalMatched {
				continue
			}
		}

		filtered = append(filtered, t)
	}

	return filtered
}

// DefaultTargets provides a curated catalog of company career portals.
func DefaultTargets() []domain.PortalTarget {
	return []domain.PortalTarget{
		{
			Company:    "Nike",
			PortalType: "generic",
			BaseURL:    "https://careers.nike.com/jobs",
			SiteName:   "Nike Global Careers",
			Enabled:    true,
		},
		{
			Company:    "Jio Careers",
			PortalType: "generic",
			BaseURL:    "https://careers.jio.com/frmjobsearch.aspx",
			SiteName:   "Jio Career Opportunities",
			Enabled:    true,
		},
		// Workday Targets
		{
			Company:    "Adobe",
			PortalType: "workday",
			BaseURL:    "https://adobe.wd5.myworkdayjobs.com/external_experienced",
			Tenant:     "adobe",
			SiteName:   "external_experienced",
			Enabled:    true,
		},
		{
			Company:    "Walmart",
			PortalType: "workday",
			BaseURL:    "https://walmart.wd5.myworkdayjobs.com/WalmartExternal",
			Tenant:     "walmart",
			SiteName:   "WalmartExternal",
			Enabled:    true,
		},
		{
			Company:    "Nvidia",
			PortalType: "workday",
			BaseURL:    "https://nvidia.wd5.myworkdayjobs.com/NVIDIAExternalCareerSite",
			Tenant:     "nvidia",
			SiteName:   "NVIDIAExternalCareerSite",
			Enabled:    true,
		},
		{
			Company:    "Salesforce",
			PortalType: "workday",
			BaseURL:    "https://salesforce.wd5.myworkdayjobs.com/External_Career_Site",
			Tenant:     "salesforce",
			SiteName:   "External_Career_Site",
			Enabled:    true,
		},
		{
			Company:    "Autodesk",
			PortalType: "workday",
			BaseURL:    "https://autodesk.wd1.myworkdayjobs.com/Ext",
			Tenant:     "autodesk",
			SiteName:   "Ext",
			Enabled:    true,
		},
		// Greenhouse Targets
		{
			Company:    "Stripe",
			PortalType: "greenhouse",
			BaseURL:    "https://boards.greenhouse.io/stripe",
			Tenant:     "stripe",
			Enabled:    true,
		},
		{
			Company:    "Figma",
			PortalType: "greenhouse",
			BaseURL:    "https://boards.greenhouse.io/figma",
			Tenant:     "figma",
			Enabled:    true,
		},
		{
			Company:    "Discord",
			PortalType: "greenhouse",
			BaseURL:    "https://boards.greenhouse.io/discord",
			Tenant:     "discord",
			Enabled:    true,
		},
		// Lever Targets
		{
			Company:    "Netflix Games",
			PortalType: "lever",
			BaseURL:    "https://jobs.lever.co/netflix",
			Tenant:     "netflix",
			Enabled:    true,
		},
		// Oracle Cloud HCM Targets
		{
			Company:    "Oracle Careers",
			PortalType: "oracle",
			BaseURL:    "https://eeho.fa.us2.oraclecloud.com/hcmUI/CandidateExperience/en/sites/CX_1",
			SiteName:   "CX_1",
			Enabled:    true,
		},
	}
}

func loadDotEnv() {
	envFiles := []string{".env", "../.env"}
	for _, envFile := range envFiles {
		data, err := os.ReadFile(envFile)
		if err != nil {
			continue
		}
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				k := strings.TrimSpace(parts[0])
				v := strings.TrimSpace(parts[1])
				v = strings.Trim(v, `"'`)
				if os.Getenv(k) == "" {
					os.Setenv(k, v)
				}
			}
		}
		break
	}
}
