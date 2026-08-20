package generic

import (
	"testing"

	"poc-hire/pkg/domain"
)

func TestGenericSupports(t *testing.T) {
	p := NewPlugin(nil)

	tests := []struct {
		name     string
		target   domain.PortalTarget
		expected bool
	}{
		{
			name: "Generic type",
			target: domain.PortalTarget{
				PortalType: "generic",
				BaseURL:    "https://example.com/careers",
			},
			expected: true,
		},
		{
			name: "Workday type",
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

func TestCleanText(t *testing.T) {
	short := "Hello World"
	if cleanText(short) != short {
		t.Errorf("expected %s, got %s", short, cleanText(short))
	}
}
