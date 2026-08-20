package lever

import (
	"testing"

	"poc-hire/pkg/domain"
)

func TestLeverSupports(t *testing.T) {
	p := NewPlugin(nil)

	tests := []struct {
		name     string
		target   domain.PortalTarget
		expected bool
	}{
		{
			name: "Lever type",
			target: domain.PortalTarget{
				PortalType: "lever",
				BaseURL:    "https://example.com",
			},
			expected: true,
		},
		{
			name: "lever.co domain",
			target: domain.PortalTarget{
				PortalType: "custom",
				BaseURL:    "https://jobs.lever.co/netflix",
			},
			expected: true,
		},
		{
			name: "Other portal",
			target: domain.PortalTarget{
				PortalType: "workday",
				BaseURL:    "https://adobe.wd5.myworkdayjobs.com",
			},
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := p.Supports(tc.target)
			if actual != tc.expected {
				t.Errorf("expected %v, got %v", tc.expected, actual)
			}
		})
	}
}

func TestExtractSiteName(t *testing.T) {
	tests := []struct {
		url      string
		expected string
	}{
		{"https://jobs.lever.co/netflix", "netflix"},
		{"https://jobs.lever.co/spotify/", "spotify"},
	}

	for _, tc := range tests {
		site := extractSiteName(tc.url)
		if site != tc.expected {
			t.Errorf("extractSiteName(%s) = %s, expected %s", tc.url, site, tc.expected)
		}
	}
}
