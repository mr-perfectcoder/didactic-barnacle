package exporter

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"poc-hire/pkg/crawler"
	"poc-hire/pkg/domain"
)

// PrintTable formats the crawl results into a clean CLI terminal view.
func PrintTable(w io.Writer, result *crawler.CrawlResult) {
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "==========================================================================================")
	fmt.Fprintln(w, "                            🤖 SENIOR RECRUITER AI SUMMARY                                ")
	fmt.Fprintln(w, "==========================================================================================")
	if result.Criteria != nil {
		fmt.Fprintf(w, "🎯 Target Role:       %s\n", result.Criteria.RoleTitle)
		fmt.Fprintf(w, "📅 Experience Level:  %d+ years\n", result.Criteria.ExperienceYears)
		fmt.Fprintf(w, "⚡ Core Tech Stack:   %s\n", strings.Join(result.Criteria.CoreSkills, ", "))
		if len(result.Criteria.PreferredSkills) > 0 {
			fmt.Fprintf(w, "🌟 Preferred Skills:  %s\n", strings.Join(result.Criteria.PreferredSkills, ", "))
		}
		if result.Criteria.RecruiterNotes != "" {
			fmt.Fprintf(w, "📝 Recruiter Notes:   %s\n", result.Criteria.RecruiterNotes)
		}
	}
	fmt.Fprintf(w, "📊 Total Crawled:     %d listings across portals (Active & Fresh: %d) in %v\n",
		result.TotalCrawled, len(result.ScoredJobs), result.Duration.Round(time.Millisecond))
	fmt.Fprintln(w, "------------------------------------------------------------------------------------------")

	if len(result.ScoredJobs) == 0 {
		fmt.Fprintln(w, "No active matching jobs found for this query.")
		return
	}

	// Sort jobs descending by match score
	sortedJobs := make([]domain.ScoredJob, len(result.ScoredJobs))
	copy(sortedJobs, result.ScoredJobs)
	sort.Slice(sortedJobs, func(i, j int) bool {
		return sortedJobs[i].MatchScore > sortedJobs[j].MatchScore
	})

	fmt.Fprintln(w, "")
	fmt.Fprintf(w, "%-6s | %-16s | %-32s | %-12s | %-18s | %s\n",
		"SCORE", "COMPANY", "ROLE TITLE", "PORTAL", "FIT", "APPLY LINK")
	fmt.Fprintln(w, "-------+------------------+----------------------------------+--------------+--------------------+------------------------------------------------------")

	for _, sj := range sortedJobs {
		scoreBadge := fmt.Sprintf("%3d/100", sj.MatchScore)
		if sj.MatchScore >= 80 {
			scoreBadge = fmt.Sprintf("🌟 %2d%%", sj.MatchScore)
		} else if sj.MatchScore >= 60 {
			scoreBadge = fmt.Sprintf("👍 %2d%%", sj.MatchScore)
		} else {
			scoreBadge = fmt.Sprintf("   %2d%%", sj.MatchScore)
		}

		title := sj.Job.Title
		if len(title) > 32 {
			title = title[:29] + "..."
		}

		company := sj.Job.Company
		if len(company) > 16 {
			company = company[:13] + "..."
		}

		fit := sj.ExperienceMatch
		if len(fit) > 18 {
			fit = fit[:15] + "..."
		}

		fmt.Fprintf(w, "%-6s | %-16s | %-32s | %-12s | %-18s | %s\n",
			scoreBadge, company, title, sj.Job.PortalType, fit, sj.Job.ApplyURL)

		if sj.RecruiterSummary != "" {
			fmt.Fprintf(w, "       ↳ 💡 AI Recruiter: %s\n", sj.RecruiterSummary)
			if len(sj.MatchedSkills) > 0 {
				fmt.Fprintf(w, "       ↳ ✅ Skills Matched: %s\n", strings.Join(sj.MatchedSkills, ", "))
			}
			if len(sj.MissingSkills) > 0 {
				fmt.Fprintf(w, "       ↳ ⚠️ Gaps: %s\n", strings.Join(sj.MissingSkills, ", "))
			}
			fmt.Fprintln(w, "       -----------------------------------------------------------------------------------")
		}
	}
}

// ExportJSON writes the full structured crawl results to a JSON file.
func ExportJSON(filePath string, result *crawler.CrawlResult) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal crawl result to json: %w", err)
	}
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write json output to %s: %w", filePath, err)
	}
	return nil
}

// ExportMarkdown generates a formatted Markdown report.
func ExportMarkdown(filePath string, result *crawler.CrawlResult) error {
	var b strings.Builder

	b.WriteString("# AI Job Crawler Report\n\n")
	b.WriteString(fmt.Sprintf("**Generated At**: %s  \n", time.Now().Format(time.RFC1123)))
	if result.Criteria != nil {
		b.WriteString(fmt.Sprintf("**Query**: `%s`  \n", result.Criteria.OriginalPrompt))
	}
	b.WriteString(fmt.Sprintf("**Total Found**: %d | **Active Evaluated**: %d  \n\n", result.TotalCrawled, len(result.ScoredJobs)))

	if result.Criteria != nil {
		b.WriteString("## 🎯 AI Recruiter Search Strategy\n")
		b.WriteString(fmt.Sprintf("- **Target Role**: %s\n", result.Criteria.RoleTitle))
		b.WriteString(fmt.Sprintf("- **Target Experience**: %d+ years\n", result.Criteria.ExperienceYears))
		b.WriteString(fmt.Sprintf("- **Core Skills**: %s\n", strings.Join(result.Criteria.CoreSkills, ", ")))
		b.WriteString(fmt.Sprintf("- **Recruiter Strategy Notes**: %s\n\n", result.Criteria.RecruiterNotes))
	}

	b.WriteString("## 📋 Ranked Job Postings\n\n")

	sortedJobs := make([]domain.ScoredJob, len(result.ScoredJobs))
	copy(sortedJobs, result.ScoredJobs)
	sort.Slice(sortedJobs, func(i, j int) bool {
		return sortedJobs[i].MatchScore > sortedJobs[j].MatchScore
	})

	for i, sj := range sortedJobs {
		b.WriteString(fmt.Sprintf("### %d. %s at %s (%d%% Match)\n\n", i+1, sj.Job.Title, sj.Job.Company, sj.MatchScore))
		b.WriteString(fmt.Sprintf("- **Portal**: `%s`\n", sj.Job.PortalType))
		b.WriteString(fmt.Sprintf("- **Location**: %s\n", sj.Job.Location))
		b.WriteString(fmt.Sprintf("- **Experience Fit**: %s\n", sj.ExperienceMatch))
		b.WriteString(fmt.Sprintf("- **Recommendation**: `%s`\n", sj.Recommendation))
		b.WriteString(fmt.Sprintf("- **Apply Link**: [%s](%s)\n\n", sj.Job.ApplyURL, sj.Job.ApplyURL))
		b.WriteString(fmt.Sprintf("> **Senior Recruiter Insight**:\n> %s\n\n", sj.RecruiterSummary))

		if len(sj.MatchedSkills) > 0 {
			b.WriteString(fmt.Sprintf("**Matched Skills**: `%s`  \n", strings.Join(sj.MatchedSkills, "`, `")))
		}
		if len(sj.MissingSkills) > 0 {
			b.WriteString(fmt.Sprintf("**Missing / Bonus Skills**: `%s`  \n", strings.Join(sj.MissingSkills, "`, `")))
		}
		b.WriteString("\n---\n\n")
	}

	if err := os.WriteFile(filePath, []byte(b.String()), 0644); err != nil {
		return fmt.Errorf("failed to write markdown report to %s: %w", filePath, err)
	}
	return nil
}
