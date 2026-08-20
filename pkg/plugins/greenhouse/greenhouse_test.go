package greenhouse

import (
	"testing"

	"poc-hire/pkg/domain"
)

func TestGreenhouseSupports(t *testing.T) {
	p := NewPlugin(nil)

	tests := []struct {
		name     string
		target   domain.PortalTarget
		expected bool
	}{
		{
			name: "Greenhouse type",
			target: domain.PortalTarget{
				PortalType: "greenhouse",
				BaseURL:    "https://example.com",
			},
			expected: true,
		},
		{
			name: "greenhouse.io domain",
			target: domain.PortalTarget{
				PortalType: "custom",
				BaseURL:    "https://boards.greenhouse.io/stripe",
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

func TestExtractBoardToken(t *testing.T) {
	tests := []struct {
		url      string
		expected string
	}{
		{"https://boards.greenhouse.io/stripe", "stripe"},
		{"https://boards.greenhouse.io/figma/", "figma"},
	}

	for _, tc := range tests {
		token := extractBoardToken(tc.url)
		if token != tc.expected {
			t.Errorf("extractBoardToken(%s) = %s, expected %s", tc.url, token, tc.expected)
		}
	}
}
