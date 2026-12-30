package engine_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"fleetglance/internal/common"
	"fleetglance/internal/console/config"
	"fleetglance/internal/console/engine"
)

const (
	pollInterval = 25 * time.Millisecond
	waitLimit    = 3 * time.Second
)

func TestEnginePollsImmediatelyAndIsSingleUse(t *testing.T) {
	url := newAgent(t, func(w http.ResponseWriter, _ *http.Request) {
		writeTelemetry(t, w, 1)
	})
	// The first event must arrive well before a single tick could fire.
	e, events := startEngine(t, time.Minute, map[string]config.Ship{"alpha": {URL: url}})
	requireTelemetry(t, events, "alpha", 1)

	if _, err := startWithin(t, e); err == nil {
		t.Fatal("second start succeeded while polling")
	}
	stopEngine(t, e, nil)
	stopEngine(t, e, nil)
	requireClosed(t, events)
	if _, err := startWithin(t, e); err == nil {
		t.Fatal("restart after shutdown succeeded")
	}
}

func TestEnginePollsPeriodically(t *testing.T) {
	var polls atomic.Int64
	url := newAgent(t, func(w http.ResponseWriter, _ *http.Request) {
		writeTelemetry(t, w, polls.Add(1))
	})
	_, events := startEngine(t, pollInterval, map[string]config.Ship{"alpha": {URL: url}})
	for i := int64(1); i <= 3; i++ {
		requireTelemetry(t, events, "alpha", i)
	}
}

func TestEnginePollsShipsIndependently(t *testing.T) {
	slow, started := blockedAgent(t)
	var polls atomic.Int64
	fast := newAgent(t, func(w http.ResponseWriter, _ *http.Request) {
		writeTelemetry(t, w, polls.Add(1))
	})
	_, events := startEngine(t, pollInterval, map[string]config.Ship{
		"alpha": {URL: slow},
		"beta":  {URL: fast},
	})

	pending := await(t, started, "blocked ship to receive a request")
	// Include two fresh polls even if beta already filled the buffer.
	want := polls.Load() + 2
	for i := int64(1); i <= want; i++ {
		requireTelemetry(t, events, "beta", i)
	}
	if err := pending.Err(); err != nil {
		t.Fatalf("alpha request ended before beta made progress: %v", err)
	}
}

func TestEngineRecoversAfterHTTPError(t *testing.T) {
	var polls atomic.Int64
	url := newAgent(t, func(w http.ResponseWriter, _ *http.Request) {
		n := polls.Add(1)
		if n == 1 {
			http.Error(w, "temporarily unavailable", http.StatusServiceUnavailable)
			return
		}
		writeTelemetry(t, w, n)
	})
	_, events := startEngine(t, pollInterval, map[string]config.Ship{"alpha": {URL: url}})

	event := await(t, events, "HTTP error event")
	if event.ShipName != "alpha" || event.Telemetry != nil || event.Error == nil ||
		!strings.Contains(event.Error.Error(), "503") {
		t.Fatalf("expected a 503 error for alpha without telemetry, got %+v", event)
	}
	if status := event.Status(); !status.Online || status.Health != engine.HealthError || status.Healthy() {
		t.Fatalf("503 status = %+v, want ONLINE/ERROR", status)
	}
	requireTelemetry(t, events, "alpha", 2)
}

func TestEngineStopCancelsInFlightRequest(t *testing.T) {
	url, started := blockedAgent(t)
	e, events := startEngine(t, time.Minute, map[string]config.Ship{"alpha": {URL: url}})
	pending := await(t, started, "agent to receive a request")
	if err := pending.Err(); err != nil {
		t.Fatalf("request already ended before stop: %v", err)
	}
	stopEngine(t, e, nil)
	waitForDisconnect(t, pending)
	requireClosed(t, events)
}

func TestEngineStopWithFullEventBuffer(t *testing.T) {
	var polls atomic.Int64
	flushed := make(chan context.Context)
	url := newAgent(t, func(w http.ResponseWriter, r *http.Request) {
		// With an explicit Content-Length and no keep-alive, the client
		// closes the connection once it has read the complete response.
		w.Header().Set("Connection", "close")
		writeTelemetry(t, w, polls.Add(1))
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Errorf("flush telemetry: %v", err)
			return
		}
		holdRequest(t, r, flushed)
	})
	e, events := startEngine(t, pollInterval, map[string]config.Ship{"alpha": {URL: url}})

	// Leave the channel unread through one more response than it can hold.
	for range cap(events) + 1 {
		waitForDisconnect(t, await(t, flushed, "agent to flush telemetry"))
	}
	if cap(events) == 0 || len(events) != cap(events) {
		t.Fatalf("expected a full event buffer, got %d/%d", len(events), cap(events))
	}
	stopEngine(t, e, nil)
	for i := range cap(events) {
		requireTelemetry(t, events, "alpha", int64(i+1))
	}
	requireClosed(t, events)
}

func newAgent(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server.URL
}

func writeTelemetry(t *testing.T, w http.ResponseWriter, uptime int64) {
	t.Helper()
	body, err := json.Marshal(common.Response[common.Telemetry]{
		Data: &common.Telemetry{AgentVersion: "test-agent", Uptime: &common.Uptime{Seconds: uptime}},
	})
	if err != nil {
		t.Errorf("marshal telemetry: %v", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	_, _ = w.Write(body)
}

func blockedAgent(t *testing.T) (string, <-chan context.Context) {
	t.Helper()
	started := make(chan context.Context)
	url := newAgent(t, func(_ http.ResponseWriter, r *http.Request) {
		holdRequest(t, r, started)
	})
	return url, started
}

// Keep the handler alive so only a client disconnect can cancel the request.
// Test cancellation also releases both waits before httptest.Server.Close.
func holdRequest(t *testing.T, r *http.Request, started chan<- context.Context) {
	select {
	case started <- r.Context():
	case <-t.Context().Done():
		return
	}
	select {
	case <-r.Context().Done():
	case <-t.Context().Done():
	}
}

func waitForDisconnect(t *testing.T, request context.Context) {
	t.Helper()
	select {
	case <-request.Done():
	case <-time.After(waitLimit):
		t.Fatal("agent did not observe the client disconnect")
	}
}

func startEngine(t *testing.T, interval time.Duration, ships map[string]config.Ship) (engine.Engine, <-chan engine.Event) {
	t.Helper()
	e := engine.New(&config.Fleet{
		Version:      1,
		PullInterval: interval,
		Timeout:      time.Minute,
		Ships:        ships,
	})
	var events <-chan engine.Event
	t.Cleanup(func() { stopEngine(t, e, events) })
	events, err := startWithin(t, e)
	if err != nil {
		t.Fatalf("start engine: %v", err)
	}
	return e, events
}

func startWithin(t *testing.T, e engine.Engine) (<-chan engine.Event, error) {
	t.Helper()
	type result struct {
		events <-chan engine.Event
		err    error
	}
	done := make(chan result, 1)
	go func() {
		events, err := e.Start()
		done <- result{events, err}
	}()
	start := await(t, done, "engine start")
	return start.events, start.err
}

// Only cleanup drains events during Stop, so even a broken blocking send can
// finish after the test's bounded shutdown assertion fails.
func stopEngine(t *testing.T, e engine.Engine, drain <-chan engine.Event) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- e.Stop() }()
	deadline := time.After(waitLimit)
	for {
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("stop engine: %v", err)
			}
			return
		case _, ok := <-drain:
			if !ok {
				drain = nil
			}
		case <-deadline:
			t.Fatal("engine stop did not return")
		}
	}
}

func await[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v, ok := <-ch:
		if !ok {
			t.Fatalf("channel closed while waiting for %s", what)
		}
		return v
	case <-time.After(waitLimit):
		t.Fatalf("timed out waiting for %s", what)
		var zero T
		return zero
	}
}

func requireTelemetry(t *testing.T, events <-chan engine.Event, ship string, uptime int64) {
	t.Helper()
	event := await(t, events, "telemetry from "+ship)
	if event.ShipName != ship || event.Error != nil || event.Telemetry == nil {
		t.Fatalf("expected telemetry for %s, got %+v", ship, event)
	}
	if !event.Status().Healthy() {
		t.Fatalf("partial telemetry should be healthy, got %+v", event.Status())
	}
	if data := event.Telemetry; data.AgentVersion != "test-agent" || data.Uptime == nil || data.Uptime.Seconds != uptime {
		t.Fatalf("expected test-agent uptime %d for %s, got %+v", uptime, ship, data)
	}
}

func requireClosed(t *testing.T, events <-chan engine.Event) {
	t.Helper()
	deadline := time.After(waitLimit)
	for {
		select {
		case _, ok := <-events:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("event channel did not close after stop")
		}
	}
}
