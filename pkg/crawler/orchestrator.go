package crawler

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"poc-hire/pkg/domain"
	"poc-hire/pkg/plugins"
)

// Orchestrator coordinates AI extraction, concurrent crawling, filtering, and scoring.
type Orchestrator struct {
	registry    *plugins.Registry
	aiClient    domain.AIService
	concurrency int
	rateDelay   time.Duration
}

// NewOrchestrator creates a new Crawler Orchestrator.
func NewOrchestrator(registry *plugins.Registry, aiClient domain.AIService, concurrency int) *Orchestrator {
	if registry == nil {
		registry = plugins.DefaultRegistry()
	}
	if concurrency <= 0 {
		concurrency = 5
	}

	return &Orchestrator{
		registry:    registry,
		aiClient:    aiClient,
		concurrency: concurrency,
		rateDelay:   100 * time.Millisecond,
	}
}

// CrawlResult contains the aggregated output of a crawl operation.
type CrawlResult struct {
	Criteria     *domain.SearchCriteria `json:"criteria"`
	TotalCrawled int                    `json:"total_crawled"`
	ActiveJobs   int                    `json:"active_jobs"`
	ScoredJobs   []domain.ScoredJob     `json:"scored_jobs"`
	Errors       []string               `json:"errors,omitempty"`
	Duration     time.Duration          `json:"duration"`
}

// Run executes the complete AI-guided crawling lifecycle without streaming events.
func (o *Orchestrator) Run(ctx context.Context, rawPrompt string, targets []domain.PortalTarget, query domain.SearchQuery) (*CrawlResult, error) {
	return o.RunWithEvents(ctx, rawPrompt, targets, query, nil)
}

// RunWithEvents executes the crawl lifecycle while streaming real-time events to eventChan.
func (o *Orchestrator) RunWithEvents(ctx context.Context, rawPrompt string, targets []domain.PortalTarget, query domain.SearchQuery, eventChan chan<- domain.CrawlEvent) (*CrawlResult, error) {
	startTime := time.Now()

	sendEvent := func(evt domain.CrawlEvent) {
		if eventChan != nil {
			evt.Timestamp = time.Now()
			select {
			case eventChan <- evt:
			default:
			}
		}
	}

	sendEvent(domain.CrawlEvent{
		Type:        domain.EventStage,
		Stage:       "ai_intent_extraction",
		Message:     fmt.Sprintf("🤖 Senior Recruiter AI: Analyzing search intent for %q...", rawPrompt),
		ProgressPct: 10,
	})

	// 1. AI Intent & Criteria Extraction
	log.Printf("🤖 Senior Recruiter AI: Analyzing prompt %q...", rawPrompt)
	criteria, err := o.aiClient.ExtractSearchCriteria(ctx, rawPrompt)
	if err != nil {
		log.Printf("⚠️ Warning: Failed to extract AI criteria: %v. Falling back to raw query.", err)
		criteria = &domain.SearchCriteria{
			OriginalPrompt: rawPrompt,
			RoleTitle:      rawPrompt,
			SearchKeywords: []string{rawPrompt},
		}
		sendEvent(domain.CrawlEvent{
			Type:    domain.EventLog,
			Message: fmt.Sprintf("⚠️ AI criteria fallback: using %q", rawPrompt),
		})
	} else {
		log.Printf("🎯 AI Target Role: %s | Core Skills: %v | Exp: %d yrs",
			criteria.RoleTitle, criteria.CoreSkills, criteria.ExperienceYears)
		if len(criteria.SearchKeywords) > 0 {
			query.Keywords = criteria.SearchKeywords
		}
		sendEvent(domain.CrawlEvent{
			Type:        domain.EventCriteria,
			Criteria:    criteria,
			Message:     fmt.Sprintf("🎯 Target: %s | Core: %v | Exp: %d yrs", criteria.RoleTitle, criteria.CoreSkills, criteria.ExperienceYears),
			ProgressPct: 25,
		})
	}

	// Check cancellation
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("crawl cancelled before launch: %w", err)
	}

	// 2. Concurrent Crawling across Target Portals
	sendEvent(domain.CrawlEvent{
		Type:        domain.EventStage,
		Stage:       "crawling_portals",
		Message:     fmt.Sprintf("🚀 Scanning %d company portals concurrently (with Headless Chrome fallback)...", len(targets)),
		ProgressPct: 30,
	})

	log.Printf("🚀 Launching crawler across %d target portals (concurrency=%d)...", len(targets), o.concurrency)
	crawledJobs, crawlErrors := o.crawlTargetsWithEvents(ctx, targets, query, sendEvent)

	sendEvent(domain.CrawlEvent{
		Type:        domain.EventStage,
		Stage:       "freshness_and_scoring",
		Message:     fmt.Sprintf("📦 Crawled %d total listings. Verifying freshness and evaluating fit...", len(crawledJobs)),
		TotalFound:  len(crawledJobs),
		ProgressPct: 65,
	})

	// 3. Deduplicate and filter expired jobs
	seenURLs := make(map[string]bool)
	var activeJobs []domain.Job

	for _, j := range crawledJobs {
		key := j.ApplyURL
		if key == "" {
			key = j.ID + "_" + j.Company
		}
		if seenURLs[key] {
			continue
		}
		seenURLs[key] = true

		if query.ExcludeExpired && !j.IsActive {
			continue
		}
		activeJobs = append(activeJobs, j)
	}

	// 4. AI Evaluation & Fit Scoring
	log.Printf("🧠 Senior Recruiter AI: Evaluating %d active jobs against criteria...", len(activeJobs))
	scoredJobs, err := o.aiClient.EvaluateAndScoreJobs(ctx, criteria, activeJobs)
	if err != nil {
		log.Printf("⚠️ AI Scoring error: %v. Using unranked listings.", err)
	}

	// Filter out expired jobs and stream evaluated jobs
	var finalScored []domain.ScoredJob
	for i, sj := range scoredJobs {
		if query.ExcludeExpired && sj.IsExpiredOrClosed {
			continue
		}
		finalScored = append(finalScored, sj)

		progress := 70 + int(float64(i+1)/float64(len(scoredJobs)+1)*25.0)
		sendEvent(domain.CrawlEvent{
			Type:        domain.EventJobScored,
			ScoredJob:   &sj,
			Message:     fmt.Sprintf("🌟 Scored: %s at %s (%d%% match)", sj.Job.Title, sj.Job.Company, sj.MatchScore),
			TotalScored: len(finalScored),
			ProgressPct: progress,
		})
	}

	sendEvent(domain.CrawlEvent{
		Type:        domain.EventComplete,
		Stage:       "done",
		Message:     fmt.Sprintf("✅ Crawl complete! Ranked %d fresh jobs in %v", len(finalScored), time.Since(startTime).Round(time.Millisecond)),
		TotalFound:  len(crawledJobs),
		TotalScored: len(finalScored),
		ProgressPct: 100,
	})

	return &CrawlResult{
		Criteria:     criteria,
		TotalCrawled: len(crawledJobs),
		ActiveJobs:   len(activeJobs),
		ScoredJobs:   finalScored,
		Errors:       crawlErrors,
		Duration:     time.Since(startTime),
	}, nil
}

func (o *Orchestrator) crawlTargetsWithEvents(ctx context.Context, targets []domain.PortalTarget, query domain.SearchQuery, sendEvent func(domain.CrawlEvent)) ([]domain.Job, []string) {
	var (
		mu       sync.Mutex
		allJobs  []domain.Job
		errList  []string
		jobsChan = make(chan domain.PortalTarget, len(targets))
		wg       sync.WaitGroup
	)

	for i := 0; i < o.concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for target := range jobsChan {
				select {
				case <-ctx.Done():
					return
				default:
				}

				if o.rateDelay > 0 {
					time.Sleep(o.rateDelay)
				}

				plugin, err := o.registry.FindForTarget(target)
				if err != nil {
					mu.Lock()
					errList = append(errList, fmt.Sprintf("%s: %v", target.Company, err))
					mu.Unlock()
					continue
				}

				found, searchErr := plugin.Search(ctx, target, query)

				// Automated Headless Browser Fallback if API fails or returns 0 jobs
				if (searchErr != nil || len(found) == 0) && plugin.Name() != "headless" {
					if headlessPlugin, hErr := o.registry.Get("headless"); hErr == nil && headlessPlugin != nil {
						sendEvent(domain.CrawlEvent{
							Type:    domain.EventLog,
							Message: fmt.Sprintf("🌐 %s (%s error/empty) ➔ Activating Headless Chrome fallback...", target.Company, plugin.Name()),
						})
						hFound, hSearchErr := headlessPlugin.Search(ctx, target, query)
						if hSearchErr == nil && len(hFound) > 0 {
							found = hFound
							searchErr = nil
						}
					}
				}

				if searchErr != nil {
					mu.Lock()
					errList = append(errList, fmt.Sprintf("%s (%s): %v", target.Company, plugin.Name(), searchErr))
					mu.Unlock()
					sendEvent(domain.CrawlEvent{
						Type:    domain.EventLog,
						Message: fmt.Sprintf("⚠️ %s (%s): search error: %v", target.Company, plugin.Name(), searchErr),
					})
					continue
				}

				if len(found) > 0 {
					sendEvent(domain.CrawlEvent{
						Type:       domain.EventJobFound,
						Message:    fmt.Sprintf("🔍 %s (%s): found %d matching positions", target.Company, plugin.Name(), len(found)),
						TotalFound: len(found),
					})
				}

				// Fetch details for each job if needed
				var detailedJobs []domain.Job
				for _, j := range found {
					select {
					case <-ctx.Done():
						return
					default:
					}

					if j.Description == "" || len(j.Description) < 100 {
						if det, err := plugin.FetchDetails(ctx, target, j); err == nil && det != nil {
							detailedJobs = append(detailedJobs, *det)
							continue
						}
					}
					detailedJobs = append(detailedJobs, j)
				}

				mu.Lock()
				allJobs = append(allJobs, detailedJobs...)
				mu.Unlock()
			}
		}()
	}

	for _, t := range targets {
		jobsChan <- t
	}
	close(jobsChan)

	wg.Wait()
	return allJobs, errList
}
