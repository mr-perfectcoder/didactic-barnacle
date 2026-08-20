package workday

import (
	"testing"

	"poc-hire/pkg/domain"
)

func TestParseWorkdayURL(t *testing.T) {
	target := domain.PortalTarget{
		Company:    "Adobe",
		PortalType: "workday",
		BaseURL:    "https://adobe.wd5.myworkdayjobs.com/external_experienced",
	}

	tenant, site, host, err := parseWorkdayURL(target)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if tenant != "adobe" {
		t.Errorf("expected tenant 'adobe', got '%s'", tenant)
	}
	if site != "external_experienced" {
		t.Errorf("expected site 'external_experienced', got '%s'", site)
	}
	if host != "adobe.wd5.myworkdayjobs.com" {
		t.Errorf("expected host 'adobe.wd5.myworkdayjobs.com', got '%s'", host)
	}
}

func TestCleanHTMLDescription(t *testing.T) {
	raw := "<p>We are seeking a <b>MERN Stack</b> engineer.<br>Requirements:<li>React &amp; Node</li></p>"
	cleaned := cleanHTMLDescription(raw)

	if !testing.Short() {
		if cleaned == "" {
			t.Errorf("expected non-empty cleaned text")
		}
	}
}
