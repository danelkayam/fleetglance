package components

import (
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
)

func TestRenderIsSingleLine(t *testing.T) {
	topBar := TopBar{
		Width: 80,
		Summary: Summary{
			HealthyShips:      1,
			TotalShips:        2,
			RunningContainers: 3,
			TotalContainers:   4,
		},
		Now: time.Date(2026, 5, 11, 9, 0, 0, 0, time.UTC),
	}.Render()

	if height := lipgloss.Height(topBar); height != 1 {
		t.Fatalf("top bar height = %d, want 1", height)
	}
	if !strings.Contains(topBar, "1/2 SHIPS") || !strings.Contains(topBar, "3/4 CONTAINERS") {
		t.Fatalf("missing healthy ship or container counts: %q", topBar)
	}
	if strings.Contains(topBar, "CONSOLE") {
		t.Fatalf("top bar should not include subtitle; got %q", topBar)
	}
}
