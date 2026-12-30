package ui

import (
	"context"
	"errors"
	"fleetglance/internal/common"
	"fleetglance/internal/console/config"
	"fleetglance/internal/console/engine"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestNewModelIncludesConfiguredShipsSorted(t *testing.T) {
	model := NewModel(&config.Fleet{
		Version: 1,
		Ships: map[string]config.Ship{
			"rocinante": {URL: "http://rocinante:9800"},
			"donnager":  {URL: "http://donnager:9800"},
			"serenity":  {URL: "http://serenity:9800"},
		},
	})

	want := []string{"donnager", "rocinante", "serenity"}
	if !reflect.DeepEqual(model.shipNames, want) {
		t.Fatalf("ship names = %v, want %v", model.shipNames, want)
	}

	summary := model.summary()
	if summary.healthyShips != 0 || summary.totalShips != 3 {
		t.Fatalf("summary ships = %d/%d, want 0/3", summary.healthyShips, summary.totalShips)
	}
}

func TestNewModelDoesNotTruncateShips(t *testing.T) {
	model := NewModel(testFleetWithShips(9))

	if len(model.shipNames) != 9 {
		t.Fatalf("ship count = %d, want %d", len(model.shipNames), 9)
	}
}

func TestPendingShipStatus(t *testing.T) {
	ship := newTestModel().ships["donnager"]
	if ship.status.Online || ship.status.Health != engine.HealthPending {
		t.Fatalf("initial status = %+v, want pending", ship.status)
	}
}

func TestTelemetryEventMarksShipOnline(t *testing.T) {
	model := newTestModel()
	model = updateModel(t, model, TelemetryEventMsg(engine.Event{
		ShipName: "donnager",
		Telemetry: &common.Telemetry{
			Uptime:     &common.Uptime{Seconds: 5 * 24 * 60 * 60},
			CPU:        &common.CPU{UsagePercent: 2.1},
			Memory:     &common.Memory{UsagePercent: 23.4},
			Storage:    &common.Storage{UsagePercent: 52.8},
			Containers: &common.Containers{Running: 4, Total: 5},
		},
	}))

	ship := model.ships["donnager"]
	if !ship.status.Online || ship.status.Health != engine.HealthOK {
		t.Fatalf("status = %+v, want online and healthy", ship.status)
	}

	summary := model.summary()
	if summary.healthyShips != 1 || summary.totalShips != 2 {
		t.Fatalf("summary ships = %d/%d, want 1/2", summary.healthyShips, summary.totalShips)
	}
	if summary.runningContainers != 4 || summary.totalContainers != 5 {
		t.Fatalf("summary containers = %d/%d, want 4/5", summary.runningContainers, summary.totalContainers)
	}
}

func TestTransportErrorMarksShipOffline(t *testing.T) {
	model := newTestModel()
	model = updateModel(t, model, TelemetryEventMsg(engine.Event{
		ShipName:  "donnager",
		Telemetry: &common.Telemetry{Containers: &common.Containers{Running: 4, Total: 5}},
	}))
	model = updateModel(t, model, TelemetryEventMsg(engine.Event{
		ShipName: "donnager",
		Error:    errors.New("unreachable"),
	}))

	ship := model.ships["donnager"]
	if ship.status.Online || ship.status.Health != engine.HealthError || ship.telemetry != nil {
		t.Fatalf("got %+v, want offline error with no telemetry", ship)
	}

	summary := model.summary()
	if summary.healthyShips != 0 || summary.runningContainers != 0 || summary.totalContainers != 0 {
		t.Fatalf("summary = %+v, want no healthy ships or containers", summary)
	}
}

func TestNilTelemetrySectionsRenderWithoutPanic(t *testing.T) {
	model := newTestModel()
	model = updateModel(t, model, TelemetryEventMsg(engine.Event{
		ShipName:  "donnager",
		Telemetry: &common.Telemetry{},
	}))

	view := model.View().Content
	if !strings.Contains(view, "1/2 SHIPS") {
		t.Fatalf("partial telemetry should count as healthy: %q", view)
	}
	if !strings.Contains(view, "--") {
		t.Fatalf("view should include missing metric placeholders; got %q", view)
	}
	if !strings.Contains(view, "--/--") {
		t.Fatalf("view should include missing containers placeholder; got %q", view)
	}
}

func TestShipStatusTransitions(t *testing.T) {
	model := NewModel(testFleetWithShips(1))
	healthy := &common.Telemetry{Containers: &common.Containers{Running: 3, Total: 4}}
	for _, tt := range []struct {
		name       string
		data       *common.Telemetry
		err        error
		header     string
		value      string
		ships      string
		containers string
	}{
		{"success", healthy, nil, "ONLINE", "OK", "1/1", "3/4"},
		{"bad response", nil, agentEnvelopeError(t), "ONLINE", "ERROR", "0/1", "0/0"},
		{"timeout", nil, context.DeadlineExceeded, "OFFLINE", "TIMEOUT", "0/1", "0/0"},
		{"DNS", nil, &net.DNSError{Name: "private-host"}, "OFFLINE", "DNS", "0/1", "0/0"},
		{"transport failure", nil, errors.New("private-host: refused"), "OFFLINE", "ERROR", "0/1", "0/0"},
		{"partial recovery", &common.Telemetry{CPU: &common.CPU{}}, nil, "ONLINE", "OK", "1/1", "0/0"},
		{"full recovery", healthy, nil, "ONLINE", "OK", "1/1", "3/4"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			model = updateModel(t, model, TelemetryEventMsg{
				ShipName: "shipa", Telemetry: tt.data, Error: tt.err,
			})
			// Clock updates between completed polls must preserve the last result.
			model = updateModel(t, model, tickMsg{now: model.now.Add(time.Second)})
			view := model.View().Content
			for _, want := range []string{tt.header, tt.value, tt.ships + " SHIPS", tt.containers + " CONTAINERS"} {
				if !strings.Contains(view, want) {
					t.Fatalf("missing %q in view:\n%s", want, view)
				}
			}
			for _, forbidden := range []string{"PENDING", "FAILED", "private-host", "secret", "http://", "refused"} {
				if strings.Contains(view, forbidden) {
					t.Fatalf("unexpected %q in view:\n%s", forbidden, view)
				}
			}
		})
	}
}

func TestHealthyCountUsesConfiguredShips(t *testing.T) {
	model := NewModel(testFleetWithShips(8))
	partial := &common.Telemetry{CPU: &common.CPU{UsagePercent: 10}}
	agentErr := agentEnvelopeError(t)
	check := func(want int) {
		t.Helper()
		summary := model.summary()
		if summary.healthyShips != want || summary.totalShips != 8 {
			t.Fatalf("got %d/%d healthy ships, want %d/8", summary.healthyShips, summary.totalShips, want)
		}
		if view := model.View().Content; !strings.Contains(view, fmt.Sprintf("%d/8 SHIPS", want)) {
			t.Fatalf("expected %d/8 healthy ships in view:\n%s", want, view)
		}
	}
	check(0)
	for _, name := range model.shipNames[:7] {
		model = updateModel(t, model, TelemetryEventMsg{ShipName: name, Telemetry: partial})
	}
	check(7) // One pending.
	model = updateModel(t, model, TelemetryEventMsg{ShipName: "shiph", Telemetry: partial})
	check(8)
	model = updateModel(t, model, TelemetryEventMsg{ShipName: "shiph", Error: agentErr})
	check(7) // Online with an error.
	model = updateModel(t, model, TelemetryEventMsg{ShipName: "shiph", Error: context.DeadlineExceeded})
	check(7) // Offline.
	model = updateModel(t, model, TelemetryEventMsg{ShipName: "shipg", Error: agentErr})
	model = updateModel(t, model, TelemetryEventMsg{ShipName: "unconfigured", Telemetry: partial})
	check(6)
}

func agentEnvelopeError(t *testing.T) error {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":null,"error":{"message":"http://user:secret@private-host"}}`))
	}))
	defer server.Close()
	_, err := engine.NewClient(time.Second).Get(t.Context(), server.URL)
	if err == nil {
		t.Fatal("expected an agent error")
	}
	return err
}

func TestPendingShipsRenderPendingStatus(t *testing.T) {
	model := newTestModel()

	view := model.View().Content
	if !strings.Contains(view, "PENDING") {
		t.Fatalf("view should include pending status; got %q", view)
	}
	if !strings.Contains(view, "--") {
		t.Fatalf("view should include pending status value; got %q", view)
	}
}

func TestViewDoesNotExceedModelWidth(t *testing.T) {
	model := NewModel(testFleetWithShips(7))
	model.width = 80
	model.height = 24

	view := model.View().Content
	for line := range strings.SplitSeq(view, "\n") {
		if width := lipgloss.Width(line); width > model.width {
			t.Fatalf("line width = %d, want <= %d: %q", width, model.width, line)
		}
	}

	if height := lipgloss.Height(view); height > model.height {
		t.Fatalf("view height = %d, want <= %d", height, model.height)
	}
}

func TestViewDoesNotExceedNarrowModelWidth(t *testing.T) {
	model := NewModel(testFleetWithShips(1))
	model.width = 8
	model.height = 12

	view := model.View().Content
	for line := range strings.SplitSeq(view, "\n") {
		if width := lipgloss.Width(line); width > model.width {
			t.Fatalf("line width = %d, want <= %d: %q", width, model.width, line)
		}
	}
}

func TestEightShipViewFitsExternalTerminal(t *testing.T) {
	model := NewModel(testFleetWithShips(8))
	model.width = 132
	model.height = 36

	view := model.View().Content
	if height := lipgloss.Height(view); height > model.height {
		t.Fatalf("view height = %d, want <= %d", height, model.height)
	}

	for line := range strings.SplitSeq(view, "\n") {
		if width := lipgloss.Width(line); width > model.width {
			t.Fatalf("line width = %d, want <= %d: %q", width, model.width, line)
		}
	}
}

func TestQuitShortcuts(t *testing.T) {
	model := newTestModel()
	for _, tc := range []struct {
		name string
		msg  tea.Msg
		quit bool
	}{
		{"q", tea.KeyPressMsg{Code: 'q', Text: "q"}, true},
		{"escape", tea.KeyPressMsg{Code: tea.KeyEscape}, true},
		{"ctrl+c", tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}, true},
		{"other key", tea.KeyPressMsg{Code: 'x', Text: "x"}, false},
		{"key release", tea.KeyReleaseMsg{Code: 'q', Text: "q"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, cmd := model.Update(tc.msg)
			if cmd == nil {
				if tc.quit {
					t.Fatal("missing quit command")
				}
				return
			}
			if _, ok := cmd().(tea.QuitMsg); ok != tc.quit {
				t.Fatalf("quit = %v, want %v", ok, tc.quit)
			}
		})
	}
}

func TestViewUsesAlternateScreenAfterResize(t *testing.T) {
	model := updateModel(t, newTestModel(), tea.WindowSizeMsg{Width: 60, Height: 20})
	view := model.View()
	if !view.AltScreen {
		t.Fatal("view should use alternate screen")
	}
	if w, h := lipgloss.Size(view.Content); w != 60 || h != 20 {
		t.Fatalf("size = %dx%d, want 60x20", w, h)
	}
}

func newTestModel() Model {
	return NewModel(&config.Fleet{
		Version: 1,
		Ships: map[string]config.Ship{
			"donnager":  {URL: "http://donnager:9800"},
			"rocinante": {URL: "http://rocinante:9800"},
		},
	})
}

func updateModel(t *testing.T, model Model, msg tea.Msg) Model {
	t.Helper()

	updated, _ := model.Update(msg)
	next, ok := updated.(Model)
	if !ok {
		t.Fatalf("updated model has type %T, want ui.Model", updated)
	}

	return next
}

func testFleetWithShips(count int) *config.Fleet {
	ships := make(map[string]config.Ship, count)
	for i := range count {
		name := "ship" + string(rune('a'+i))
		ships[name] = config.Ship{URL: "http://" + name + ":9800"}
	}

	return &config.Fleet{
		Version: 1,
		Ships:   ships,
	}
}
