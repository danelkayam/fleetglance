package providers_test

import (
	"context"
	"errors"
	"fleetglance/internal/agent/providers"
	"fleetglance/internal/agent/routers"
	"fleetglance/internal/common"
	"fleetglance/internal/console/engine"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

const (
	defaultConsoleTimeout = 2 * time.Second
	pingPath              = "/_ping"
	listPath              = "/v1.48/containers/json"
)

func TestDockerTimeoutAndRecovery(t *testing.T) {
	for _, path := range []string{pingPath, listPath} {
		t.Run(path, func(t *testing.T) {
			provider, canceled := stalledDocker(t, path, nil)
			agent := httptest.NewServer(routers.NewRouter(routers.Params{TelemetryProvider: provider}))
			t.Cleanup(agent.Close)
			console := engine.NewClient(defaultConsoleTimeout)

			start := time.Now()
			data, err := console.Get(t.Context(), agent.URL)
			if err != nil {
				t.Fatalf("console failed to poll agent with stalled Docker: %v", err)
			}
			if elapsed := time.Since(start); elapsed < time.Second || elapsed >= defaultConsoleTimeout {
				t.Fatalf("expected a one-second Docker timeout before the console deadline, took %v", elapsed)
			}
			assertPartialTelemetry(t, data)
			waitForDockerCancellation(t, canceled)

			data, err = console.Get(t.Context(), agent.URL)
			if err != nil {
				t.Fatalf("poll after Docker recovery: %v", err)
			}
			want := common.Containers{Running: 1, Total: 2}
			if data.Containers == nil || *data.Containers != want {
				t.Fatalf("expected recovered containers %+v, got %+v", want, data.Containers)
			}
		})
	}
}

func TestDockerRequestCancellation(t *testing.T) {
	for _, path := range []string{pingPath, listPath} {
		t.Run(path, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			provider, canceled := stalledDocker(t, path, cancel)
			agent := httptest.NewServer(routers.NewRouter(routers.Params{TelemetryProvider: provider}))
			t.Cleanup(agent.Close)

			_, err := engine.NewClient(defaultConsoleTimeout).Get(ctx, agent.URL)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("expected the console poll to be canceled, got %v", err)
			}
			waitForDockerCancellation(t, canceled)
		})
	}
}

func TestDockerParentDeadline(t *testing.T) {
	provider, canceled := stalledDocker(t, listPath, nil)
	ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer cancel()

	start := time.Now()
	data, err := provider.GetTelemetry(ctx)
	if err != nil {
		t.Fatalf("get telemetry: %v", err)
	}
	if !errors.Is(ctx.Err(), context.DeadlineExceeded) || time.Since(start) >= time.Second {
		t.Fatalf("expected the parent deadline to end collection, took %v, context error %v", time.Since(start), ctx.Err())
	}
	assertPartialTelemetry(t, data)
	waitForDockerCancellation(t, canceled)
}

func TestDockerParentAlreadyCanceled(t *testing.T) {
	docker := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected Docker request after cancellation: %s", r.URL)
	}))
	t.Cleanup(docker.Close)
	provider := providers.NewWithDockerHost("tcp://" + docker.Listener.Addr().String())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	data, err := provider.GetTelemetry(ctx)
	if err != nil {
		t.Fatalf("get telemetry: %v", err)
	}
	assertPartialTelemetry(t, data)
}

func TestDockerUnavailable(t *testing.T) {
	provider := providers.NewWithDockerHost("unix://" + t.TempDir() + "/missing.sock")
	data, err := provider.GetTelemetry(t.Context())
	if err != nil {
		t.Fatalf("get telemetry: %v", err)
	}
	assertPartialTelemetry(t, data)
}

// Stall the first request to the selected endpoint until Moby cancels it.
// Later requests succeed so the next poll can verify recovery.
func stalledDocker(t *testing.T, path string, onStall func()) (providers.TelemetryProvider, <-chan struct{}) {
	t.Helper()
	var stalled atomic.Bool
	canceled := make(chan struct{})
	docker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == path && stalled.CompareAndSwap(false, true) {
			if onStall != nil {
				onStall()
			}
			select {
			case <-r.Context().Done():
				close(canceled)
			case <-t.Context().Done():
			}
			return
		}

		switch r.URL.Path {
		case pingPath:
			w.Header().Set("API-Version", "1.48")
		case listPath:
			if r.Method != http.MethodGet || r.URL.Query().Get("all") != "1" {
				t.Errorf("expected all containers, got %s %s", r.Method, r.URL)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"State":"running"},{"State":"exited"}]`))
		default:
			t.Errorf("unexpected Docker request: %s %s", r.Method, r.URL)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(docker.Close)
	return providers.NewWithDockerHost("tcp://" + docker.Listener.Addr().String()), canceled
}

func waitForDockerCancellation(t *testing.T, canceled <-chan struct{}) {
	t.Helper()
	select {
	case <-canceled:
	case <-time.After(750 * time.Millisecond):
		t.Fatal("Docker request was not canceled promptly")
	}
}

func assertPartialTelemetry(t *testing.T, data *common.Telemetry) {
	t.Helper()
	if data == nil || data.CPU == nil || data.Memory == nil || data.Storage == nil || data.Uptime == nil {
		t.Fatalf("expected host telemetry to be preserved, got %+v", data)
	}
	if data.Uptime.Seconds < 0 {
		t.Fatalf("expected non-negative uptime, got %d", data.Uptime.Seconds)
	}
	if data.Containers != nil {
		t.Fatalf("expected nil containers, got %+v", data.Containers)
	}
}
