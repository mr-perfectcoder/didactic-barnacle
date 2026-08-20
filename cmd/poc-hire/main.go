package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"poc-hire/pkg/ai"
	"poc-hire/pkg/config"
	"poc-hire/pkg/crawler"
	"poc-hire/pkg/domain"
	"poc-hire/pkg/exporter"
	"poc-hire/pkg/plugins"
	"poc-hire/pkg/server"

	_ "poc-hire/pkg/plugins/generic"
	_ "poc-hire/pkg/plugins/greenhouse"
	_ "poc-hire/pkg/plugins/headless"
	_ "poc-hire/pkg/plugins/lever"
	_ "poc-hire/pkg/plugins/oracle"
	_ "poc-hire/pkg/plugins/workday"
)

func main() {
	var (
		queryStr      string
		companiesStr  string
		portalsStr    string
		aiProviderStr string
		apiKey        string
		modelName     string
		concurrency   int
		jsonOutput    string
		mdOutput      string
		configPath    string
		listTargets   bool
		listPlugins   bool
		runUI         bool
		port          int
	)

	flag.StringVar(&queryStr, "q", "", "Search query or prompt (e.g., '5 years MERN job', 'Senior Golang Backend')")
	flag.StringVar(&queryStr, "query", "", "Search query or prompt")
	flag.StringVar(&companiesStr, "c", "", "Optional comma-separated companies (e.g. 'adobe,walmart'). If omitted, searches all default targets.")
	flag.StringVar(&companiesStr, "companies", "", "Optional comma-separated companies")
	flag.StringVar(&portalsStr, "p", "", "Optional comma-separated portal types (e.g. 'workday,oracle,greenhouse,lever')")
	flag.StringVar(&portalsStr, "portals", "", "Optional comma-separated portal types")
	flag.StringVar(&aiProviderStr, "ai", "", "AI Provider: 'gemini', 'openai', or 'claude' (default: gemini, or AI_PROVIDER env)")
	flag.StringVar(&aiProviderStr, "ai-provider", "", "AI Provider: 'gemini', 'openai', or 'claude'")
	flag.StringVar(&apiKey, "api-key", "", "API Key for active provider (or set GEMINI_API_KEY / OPENAI_API_KEY / ANTHROPIC_API_KEY env)")
	flag.StringVar(&modelName, "model", "", "Model name (e.g., 'gemini-2.5-flash', 'gpt-4o', 'claude-3-5-sonnet-20241022')")
	flag.IntVar(&concurrency, "concurrency", 5, "Worker pool concurrency")
	flag.StringVar(&jsonOutput, "json", "", "Optional path to export results as JSON file")
	flag.StringVar(&mdOutput, "md", "", "Optional path to export results as Markdown report")
	flag.StringVar(&configPath, "config", "", "Custom path to targets.json configuration file")
	flag.BoolVar(&listTargets, "list-targets", false, "List all pre-configured company portal targets")
	flag.BoolVar(&listPlugins, "list-plugins", false, "List all registered crawler plugins")
	flag.BoolVar(&runUI, "ui", false, "Launch embedded Web UI Dashboard in browser")
	flag.BoolVar(&runUI, "web", false, "Launch embedded Web UI Dashboard in browser")
	flag.IntVar(&port, "port", 8080, "Port for Web UI server (default: 8080)")

	flag.Parse()

	// Load configuration
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if aiProviderStr != "" {
		cfg.AIProvider = aiProviderStr
	}

	provider, activeKey, activeModel := cfg.GetActiveAIConfig()
	if apiKey != "" {
		activeKey = apiKey
	}
	if modelName != "" {
		activeModel = modelName
	}
	if concurrency > 0 {
		cfg.Concurrency = concurrency
	}

	aiService, err := ai.NewAIService(provider, activeKey, activeModel)
	if err != nil {
		log.Fatalf("Failed to initialize AI service (%s): %v", provider, err)
	}

	registry := plugins.DefaultRegistry()
	orchestrator := crawler.NewOrchestrator(registry, aiService, cfg.Concurrency)

	// List plugins command
	if listPlugins {
		fmt.Println("Registered Crawler Plugins:")
		for _, name := range registry.List() {
			fmt.Printf(" - %s\n", name)
		}
		return
	}

	// List targets command
	if listTargets {
		fmt.Println("Configured Company Portal Targets:")
		for _, t := range cfg.Targets {
			status := "enabled"
			if !t.Enabled {
				status = "disabled"
			}
			fmt.Printf(" - [%s] %-16s (%s) -> %s\n", status, t.Company, t.PortalType, t.BaseURL)
		}
		return
	}

	// Web UI Dashboard command
	if runUI {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		go func() {
			<-sigChan
			fmt.Println("\n⚠️ Shutting down Web Dashboard...")
			cancel()
		}()

		srv := server.NewServer(cfg, registry, port)
		if err := srv.Start(ctx); err != nil {
			log.Fatalf("Server error: %v", err)
		}
		return
	}

	// If no query is provided, show usage help
	if strings.TrimSpace(queryStr) == "" {
		fmt.Println("=========================================================================")
		fmt.Println("               poc-hire: AI-Powered Job Crawler Engine                   ")
		fmt.Println("=========================================================================")
		fmt.Println("Usage:")
		fmt.Println("  poc-hire -q <query> [options]")
		fmt.Println("")
		fmt.Println("Examples:")
		fmt.Println("  # Crawl across all default companies & portals for 5 years MERN jobs:")
		fmt.Println("  poc-hire -q \"5 years MERN job\"")
		fmt.Println("")
		fmt.Println("  # Crawl specific companies:")
		fmt.Println("  poc-hire -q \"5 years MERN job\" -c adobe,walmart,stripe")
		fmt.Println("")
		fmt.Println("  # Crawl only Workday portals and export report to markdown:")
		fmt.Println("  poc-hire -q \"Senior Backend Go\" -p workday --md report.md")
		fmt.Println("")
		fmt.Println("Flags:")
		flag.PrintDefaults()
		return
	}

	// Filter targets based on user company/portal flags
	var companies []string
	if companiesStr != "" {
		for _, c := range strings.Split(companiesStr, ",") {
			if trimmed := strings.TrimSpace(c); trimmed != "" {
				companies = append(companies, trimmed)
			}
		}
	}

	var portalFilter []string
	if portalsStr != "" {
		for _, p := range strings.Split(portalsStr, ",") {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				portalFilter = append(portalFilter, trimmed)
			}
		}
	}

	targets := cfg.FilterTargets(companies, portalFilter)
	if len(targets) == 0 {
		log.Fatalf("No active portal targets found matching companies=%v portals=%v", companies, portalFilter)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown on interrupt
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n⚠️ Interrupted. Cancelling crawl...")
		cancel()
	}()

	query := domain.SearchQuery{
		RawQuery:       queryStr,
		ExcludeExpired: true,
		Limit:          20,
	}

	if activeKey == "" {
		fmt.Printf("💡 Note: No API key set for provider %q. Engine will crawl and extract keyword matches. Set %s_API_KEY for Senior Recruiter AI fit scoring.\n",
			provider, strings.ToUpper(provider))
	}

	result, err := orchestrator.Run(ctx, queryStr, targets, query)
	if err != nil {
		log.Fatalf("Crawl error: %v", err)
	}

	// Print CLI Table
	exporter.PrintTable(os.Stdout, result)

	// Save JSON if requested
	if jsonOutput != "" {
		if err := exporter.ExportJSON(jsonOutput, result); err != nil {
			log.Printf("Failed to export JSON: %v", err)
		} else {
			fmt.Printf("\n💾 Saved structured JSON output to %s\n", jsonOutput)
		}
	}

	// Save Markdown if requested
	if mdOutput != "" {
		if err := exporter.ExportMarkdown(mdOutput, result); err != nil {
			log.Printf("Failed to export Markdown: %v", err)
		} else {
			fmt.Printf("📝 Saved Markdown report to %s\n", mdOutput)
		}
	}
}
