package oracle

import (
	"testing"

	"poc-hire/pkg/domain"
)

func TestOraclePluginSupports(t *testing.T) {
	p := NewPlugin(nil)

	tests := []struct {
		name     string
		target   domain.PortalTarget
		expected bool
	}{
		{
			name: "PortalType match",
			target: domain.PortalTarget{
				PortalType: "oracle",
				BaseURL:    "https://example.com",
			},
			expected: true,
		},
		{
			name: "oraclecloud.com URL match",
			target: domain.PortalTarget{
				PortalType: "custom",
				BaseURL:    "https://eeho.fa.us2.oraclecloud.com/hcmUI",
			},
			expected: true,
		},
		{
			name: "taleo.net URL match",
			target: domain.PortalTarget{
				PortalType: "custom",
				BaseURL:    "https://company.taleo.net/careersection",
			},
			expected: true,
		},
		{
			name: "Unsupported target",
			target: domain.PortalTarget{
				PortalType: "greenhouse",
				BaseURL:    "https://boards.greenhouse.io/stripe",
			},
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := p.Supports(tc.target)
			if actual != tc.expected {
				t.Errorf("Supports() = %v, expected %v", actual, tc.expected)
			}
		})
	}
}

func TestCleanHTMLDescription(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains string
	}{
		{
			name:     "br and p tags",
			input:    "<p>Hello<br>World</p>",
			contains: "Hello\nWorld",
		},
		{
			name:     "HTML entities",
			input:    "Golang &amp; React",
			contains: "Golang & React",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := cleanHTMLDescription(tc.input)
			if actual != tc.contains {
				t.Errorf("cleanHTMLDescription() = %q, expected %q", actual, tc.contains)
			}
		})
	}
}
