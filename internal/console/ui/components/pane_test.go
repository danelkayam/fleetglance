package components

import (
	"fleetglance/internal/common"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestConstrainedCompactPaneShowsAllSummaryRows(t *testing.T) {
	pane := Pane{
		Ship: Ship{
			Name: "ship-a",
			Telemetry: &common.Telemetry{
				UptimeSeconds: 90,
				CPU:           &common.CPU{UsagePercent: 50},
				Memory:        &common.Memory{UsagePercent: 50},
				Storage:       &common.Storage{UsagePercent: 50},
				Containers:    &common.Containers{Running: 1, Total: 2},
			},
			Status: StatusOnline,
		},
		Width:   27,
		Height:  9,
		Compact: true,
	}.Render()

	if w, h := lipgloss.Size(pane); w != 27 || h != 9 {
		t.Fatalf("outer size = %dx%d, want 27x9", w, h)
	}

	for _, want := range []string{"STATUS", "CPU", "RAM", "DISK", "UPTIME", "CONT"} {
		if !strings.Contains(pane, want) {
			t.Fatalf("compact pane should include %q; got %q", want, pane)
		}
	}
}

func TestCompactPaneHeaderGap(t *testing.T) {
	lines := addHeaderGap([]string{"header", "STATUS"}, 10)

	if len(lines) != 3 {
		t.Fatalf("line count = %d, want 3", len(lines))
	}
	if width := lipgloss.Width(lines[1]); width != 10 {
		t.Fatalf("header gap width = %d, want 10", width)
	}
	if strings.TrimSpace(stripANSI(lines[1])) != "" {
		t.Fatalf("header gap should be blank; got %q", lines[1])
	}
}
