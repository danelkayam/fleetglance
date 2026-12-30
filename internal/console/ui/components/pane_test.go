package components

import (
	"fleetglance/internal/common"
	"fleetglance/internal/console/engine"
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestPaneReachabilityAndHealth(t *testing.T) {
	for _, tt := range []struct {
		status engine.PollStatus
		header string
		value  string
	}{
		{engine.PollStatus{}, MutedValueStyle.Render("PENDING"), MutedValueStyle.Render("--")},
		{engine.PollStatus{Online: true, Health: engine.HealthOK}, OnlineStyle.Render("ONLINE"), OnlineStyle.Render("OK")},
		{engine.PollStatus{Online: true, Health: engine.HealthError}, OnlineStyle.Render("ONLINE"), FailedStyle.Render("ERROR")},
		{engine.PollStatus{Online: true, Health: engine.HealthTimeout}, OnlineStyle.Render("ONLINE"), FailedStyle.Render("TIMEOUT")},
		{engine.PollStatus{Health: engine.HealthTimeout}, FailedStyle.Render("OFFLINE"), FailedStyle.Render("TIMEOUT")},
		{engine.PollStatus{Health: engine.HealthDNS}, FailedStyle.Render("OFFLINE"), FailedStyle.Render("DNS")},
		{engine.PollStatus{Health: engine.HealthError}, FailedStyle.Render("OFFLINE"), FailedStyle.Render("ERROR")},
	} {
		t.Run(stripANSI(tt.header)+"/"+stripANSI(tt.value), func(t *testing.T) {
			for width := minPaneWidth; width <= preferredPaneWidth; width++ {
				pane := Pane{
					Ship:    Ship{Name: "long-ship-name", Status: tt.status},
					Width:   width,
					Height:  9,
					Compact: true,
				}.Render()
				if w, h := lipgloss.Size(pane); w != width || h != 9 {
					t.Fatalf("got %dx%d, want %dx9:\n%s", w, h, width, stripANSI(pane))
				}
				lines := strings.Split(pane, "\n")
				if !strings.Contains(lines[1], tt.header) || !strings.Contains(lines[2], "STATUS") ||
					!strings.Contains(lines[2], tt.value) || !strings.Contains(lines[3], "CPU") {
					t.Fatalf("truncated, wrapped or incorrectly styled status at width %d:\n%s", width, stripANSI(pane))
				}
			}
		})
	}
}

func TestEightShipScreenAtMinimumSize(t *testing.T) {
	ships := make([]Ship, 8)
	for i := range ships {
		ships[i] = Ship{
			Name:   fmt.Sprintf("ship-%d", i),
			Status: engine.PollStatus{Online: i%2 == 0, Health: engine.HealthTimeout},
		}
	}
	screen := stripANSI(Render(Model{Width: 80, Height: 24, Ships: ships, Summary: Summary{TotalShips: 8}}))
	if w, h := lipgloss.Size(screen); w != 80 || h != 24 {
		t.Fatalf("screen size = %dx%d, want 80x24:\n%s", w, h, screen)
	}
	for label, want := range map[string]int{"0/8 SHIPS": 1, "ONLINE": 4, "OFFLINE": 4, "STATUS TIMEOUT": 8, "CONT --/--": 8} {
		if got := strings.Count(screen, label); got != want {
			t.Fatalf("count of %q = %d, want %d:\n%s", label, got, want, screen)
		}
	}
}

func TestPaneUptime(t *testing.T) {
	for _, tt := range []struct {
		name      string
		telemetry *common.Telemetry
		want      string
	}{
		{"no telemetry", nil, "--"},
		{"unavailable uptime", &common.Telemetry{}, "--"},
		{"zero seconds", &common.Telemetry{Uptime: &common.Uptime{Seconds: 0}}, "0m"},
		{"one second", &common.Telemetry{Uptime: &common.Uptime{Seconds: 1}}, "0m"},
		{"one minute", &common.Telemetry{Uptime: &common.Uptime{Seconds: 60}}, "1m"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			pane := Pane{
				Ship:    Ship{Name: "ship-a", Telemetry: tt.telemetry},
				Width:   27,
				Height:  9,
				Compact: true,
			}.Render()
			text := strings.Join(strings.Fields(stripANSI(pane)), " ")
			if !strings.Contains(text, "UPTIME "+tt.want+" ") {
				t.Fatalf("expected UPTIME %s in pane:\n%s", tt.want, stripANSI(pane))
			}
		})
	}
}

func TestConstrainedCompactPaneShowsAllSummaryRows(t *testing.T) {
	pane := Pane{
		Ship: Ship{
			Name: "ship-a",
			Telemetry: &common.Telemetry{
				Uptime:     &common.Uptime{Seconds: 90},
				CPU:        &common.CPU{UsagePercent: 50},
				Memory:     &common.Memory{UsagePercent: 50},
				Storage:    &common.Storage{UsagePercent: 50},
				Containers: &common.Containers{Running: 1, Total: 2},
			},
			Status: engine.PollStatus{Online: true, Health: engine.HealthOK},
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
