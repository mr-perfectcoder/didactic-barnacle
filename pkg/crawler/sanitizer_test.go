package crawler

import (
	"strings"
	"testing"
)

func TestSanitizeHTML(t *testing.T) {
	rawHTML := `
		<!DOCTYPE html>
		<html>
		<head>
			<style>body { color: red; }</style>
			<script>console.log("secret tracker");</script>
		</head>
		<body>
			<header><nav><a href="/">Home</a></nav></header>
			<div class="cookie-banner">Accept all cookies to continue</div>
			<h1>Senior Fullstack Developer (MERN)</h1>
			<p>Location: Remote &bull; Experience: 5+ years</p>
			<div>
				<h3>Requirements:</h3>
				<ul>
					<li>5+ years React &amp; Node.js experience</li>
					<li>MongoDB &amp; Express.js</li>
				</ul>
			</div>
			<footer>&copy; 2026 Enterprise Corp. All rights reserved.</footer>
		</body>
		</html>
	`

	cleaned := SanitizeHTML(rawHTML)

	// Verify no script or style leaked
	if strings.Contains(cleaned, "secret tracker") || strings.Contains(cleaned, "color: red") {
		t.Errorf("SanitizeHTML failed: found script/style in output: %s", cleaned)
	}

	// Verify header/nav/footer/cookie banner stripped
	if strings.Contains(cleaned, "Accept all cookies") {
		t.Errorf("SanitizeHTML failed: cookie banner not stripped")
	}

	// Verify essential content retained
	if !strings.Contains(cleaned, "Senior Fullstack Developer (MERN)") {
		t.Errorf("SanitizeHTML failed: missing job title")
	}
	if !strings.Contains(cleaned, "5+ years React & Node.js experience") {
		t.Errorf("SanitizeHTML failed: missing decoded content. Got:\n%s", cleaned)
	}
}
