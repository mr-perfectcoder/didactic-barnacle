package config

import (
	"testing"
)

func TestFilterTargets(t *testing.T) {
	cfg := DefaultConfig()

	// Filter by company
	filtered := cfg.FilterTargets([]string{"adobe"}, nil)
	if len(filtered) != 1 {
		t.Fatalf("expected 1 target for adobe, got %d", len(filtered))
	}
	if filtered[0].Company != "Adobe" {
		t.Errorf("expected Adobe, got %s", filtered[0].Company)
	}

	// Filter by portal
	filteredPortals := cfg.FilterTargets(nil, []string{"workday"})
	if len(filteredPortals) == 0 {
		t.Fatalf("expected workday targets, got 0")
	}
	for _, p := range filteredPortals {
		if p.PortalType != "workday" {
			t.Errorf("expected workday portal, got %s", p.PortalType)
		}
	}
}
