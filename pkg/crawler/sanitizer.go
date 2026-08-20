package crawler

import (
	"html"
	"regexp"
	"strings"
)

var (
	// Regex patterns for noisy HTML elements
	scriptRegex   = regexp.MustCompile(`(?is)<script.*?>.*?</script>`)
	styleRegex    = regexp.MustCompile(`(?is)<style.*?>.*?</style>`)
	svgRegex      = regexp.MustCompile(`(?is)<svg.*?>.*?</svg>`)
	iframeRegex   = regexp.MustCompile(`(?is)<iframe.*?>.*?</iframe>`)
	navRegex      = regexp.MustCompile(`(?is)<nav.*?>.*?</nav>`)
	headerRegex   = regexp.MustCompile(`(?is)<header.*?>.*?</header>`)
	footerRegex   = regexp.MustCompile(`(?is)<footer.*?>.*?</footer>`)
	noscriptRegex = regexp.MustCompile(`(?is)<noscript.*?>.*?</noscript>`)
	cookieRegex   = regexp.MustCompile(`(?is)<div[^>]*(?:cookie|gdpr|consent|banner)[^>]*>.*?</div>`)
	tagRegex      = regexp.MustCompile(`<[^>]+>`)
	whitespaceReg = regexp.MustCompile(`[ \t\r\f]+`)
	multiLineReg  = regexp.MustCompile(`\n{3,}`)
)

// SanitizeHTML strips scripts, styles, SVGs, headers, footers, navigation, and HTML tags,
// returning clean, semantic plain text optimized for LLM token efficiency.
func SanitizeHTML(rawHTML string) string {
	if strings.TrimSpace(rawHTML) == "" {
		return ""
	}

	// 1. Remove non-content elements
	text := scriptRegex.ReplaceAllString(rawHTML, " ")
	text = styleRegex.ReplaceAllString(text, " ")
	text = svgRegex.ReplaceAllString(text, " ")
	text = iframeRegex.ReplaceAllString(text, " ")
	text = navRegex.ReplaceAllString(text, " ")
	text = headerRegex.ReplaceAllString(text, " ")
	text = footerRegex.ReplaceAllString(text, " ")
	text = noscriptRegex.ReplaceAllString(text, " ")
	text = cookieRegex.ReplaceAllString(text, " ")

	// 2. Convert block separators to newlines
	text = strings.ReplaceAll(text, "<br>", "\n")
	text = strings.ReplaceAll(text, "<br/>", "\n")
	text = strings.ReplaceAll(text, "<br />", "\n")
	text = strings.ReplaceAll(text, "</p>", "\n\n")
	text = strings.ReplaceAll(text, "</li>", "\n")
	text = strings.ReplaceAll(text, "</div>", "\n")
	text = strings.ReplaceAll(text, "</tr>", "\n")
	text = strings.ReplaceAll(text, "</h1>", "\n\n")
	text = strings.ReplaceAll(text, "</h2>", "\n\n")
	text = strings.ReplaceAll(text, "</h3>", "\n\n")
	text = strings.ReplaceAll(text, "</h4>", "\n\n")

	// 3. Remove all remaining HTML tags
	text = tagRegex.ReplaceAllString(text, " ")

	// 4. Decode HTML entities (&amp;, &nbsp;, &quot;, &#39;, etc.)
	text = html.UnescapeString(text)
	text = strings.ReplaceAll(text, "\u00a0", " ") // Non-breaking space

	// 5. Clean whitespace & newlines
	lines := strings.Split(text, "\n")
	var cleanLines []string
	for _, l := range lines {
		trimmed := strings.TrimSpace(whitespaceReg.ReplaceAllString(l, " "))
		// Filter out common boilerplate lines (e.g. cookie disclaimers, skip to content)
		if isBoilerplate(trimmed) {
			continue
		}
		if trimmed != "" {
			cleanLines = append(cleanLines, trimmed)
		}
	}

	result := strings.Join(cleanLines, "\n")
	return multiLineReg.ReplaceAllString(result, "\n\n")
}

func isBoilerplate(line string) bool {
	lower := strings.ToLower(line)
	if len(line) < 3 {
		return false
	}
	boilerplateKeywords := []string{
		"cookie policy", "privacy preference", "all rights reserved",
		"terms of use", "manage cookies", "accept all cookies",
		"skip to main content", "skip to content", "javascript is disabled",
		"enable javascript", "strictly necessary cookies",
	}
	for _, kw := range boilerplateKeywords {
		if strings.Contains(lower, kw) && len(line) < 150 {
			return true
		}
	}
	return false
}
