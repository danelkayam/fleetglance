package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
	"time"

	"fleetglance/internal/common"
)

func TestClientGetTelemetrySuccess(t *testing.T) {
	wantTelemetry := common.Telemetry{
		AgentVersion: "test-version",
		Timestamp:    time.Date(2026, 5, 6, 12, 0, 0, 0, time.UTC),
		Uptime:       &common.Uptime{Seconds: 123},
		CPU: &common.CPU{
			UsagePercent: 12.5,
		},
		Memory: &common.Memory{
			UsedBytes:    1024,
			TotalBytes:   2048,
			UsagePercent: 50,
		},
		Storage: &common.Storage{
			UsedBytes:    4096,
			TotalBytes:   8192,
			UsagePercent: 50,
		},
		Containers: &common.Containers{
			Running: 2,
			Total:   3,
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/telemetry" {
			t.Fatalf("expected telemetry path, got %q", r.URL.Path)
		}
		if r.Method != http.MethodGet {
			t.Fatalf("expected method %s, got %s", http.MethodGet, r.Method)
		}
		if accept := r.Header.Get("Accept"); accept != "application/json" {
			t.Fatalf("expected Accept application/json, got %q", accept)
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(common.Response[common.Telemetry]{
			Data:  &wantTelemetry,
			Error: nil,
		}); err != nil {
			t.Fatalf("encode response: %v", err)
		}
	}))
	defer server.Close()

	got, err := NewClient(time.Second).Get(context.Background(), server.URL)
	if err != nil {
		t.Fatalf("get telemetry: %v", err)
	}

	if got.AgentVersion != wantTelemetry.AgentVersion {
		t.Fatalf("expected agent version %q, got %q", wantTelemetry.AgentVersion, got.AgentVersion)
	}
	if !got.Timestamp.Equal(wantTelemetry.Timestamp) {
		t.Fatalf("expected timestamp %s, got %s", wantTelemetry.Timestamp, got.Timestamp)
	}
	if got.Uptime == nil || got.Uptime.Seconds != wantTelemetry.Uptime.Seconds {
		t.Fatalf("expected uptime %+v, got %+v", wantTelemetry.Uptime, got.Uptime)
	}
	if got.CPU == nil || got.CPU.UsagePercent != wantTelemetry.CPU.UsagePercent {
		t.Fatalf("expected cpu telemetry %#v, got %#v", wantTelemetry.CPU, got.CPU)
	}
	if status := (Event{Telemetry: got}).Status(); !status.Online || status.Health != HealthOK {
		t.Fatalf("successful poll status = %+v", status)
	}
}

func TestClientUnavailableUptimeKeepsPollHealthy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"uptime":null,"cpu":{"usage_percent":12.5}}}`))
	}))
	defer server.Close()

	data, err := NewClient(time.Second).Get(t.Context(), server.URL)
	event := Event{Telemetry: data, Error: err}
	if !event.Status().Healthy() {
		t.Fatalf("expected a healthy poll with unavailable uptime, got %+v", event)
	}
	if data.Uptime != nil || data.CPU == nil || data.CPU.UsagePercent != 12.5 {
		t.Fatalf("expected nil uptime and preserved CPU usage, got %+v", data)
	}
}

func TestClientGetTelemetryDoesNotDuplicateTelemetryPath(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		telemetry := common.Telemetry{AgentVersion: "test-version"}
		if err := json.NewEncoder(w).Encode(common.Response[common.Telemetry]{
			Data: &telemetry,
		}); err != nil {
			t.Fatalf("encode response: %v", err)
		}
	}))
	defer server.Close()

	_, err := NewClient(time.Second).Get(context.Background(), server.URL+"/api/telemetry")
	if err != nil {
		t.Fatalf("get telemetry: %v", err)
	}

	if gotPath != "/api/telemetry" {
		t.Fatalf("expected existing telemetry path to be reused, got %q", gotPath)
	}
}

func TestAppendPath(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{
			raw:  "http://host:9800",
			want: "http://host:9800/api/telemetry",
		},
		{
			raw:  "http://host:9800/",
			want: "http://host:9800/api/telemetry",
		},
		{
			raw:  "http://host:9800/api/telemetry",
			want: "http://host:9800/api/telemetry",
		},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			if got := appendPath(tt.raw); got != tt.want {
				t.Fatalf("appendPath(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestClientGetTelemetryErrors(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		wantErr string
	}{
		{
			name: "not found",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.NotFound(w, r)
			},
			wantErr: "unexpected status 404",
		},
		{
			name: "server error",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "failure", http.StatusInternalServerError)
			},
			wantErr: "unexpected status 500",
		},
		{
			name: "service unavailable",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"data":null,"error":{"message":"timeout"}}`))
			},
			wantErr: "unexpected status 503",
		},
		{
			name: "redirect",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/telemetry" {
					t.Errorf("unexpected redirected request to %s", r.URL.Path)
					return
				}
				http.Redirect(w, r, "/login", http.StatusFound)
			},
			wantErr: "unexpected status 302",
		},
		{
			name: "malformed redirect target",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Location", "http://%zz")
				w.WriteHeader(http.StatusFound)
			},
			wantErr: "unexpected status 302",
		},
		{
			name: "non ok status",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusBadGateway)
			},
			wantErr: "unexpected status 502",
		},
		{
			name: "invalid json",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte("{"))
			},
			wantErr: "decode telemetry response",
		},
		{
			name: "error envelope",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				err := json.NewEncoder(w).Encode(common.Response[common.Telemetry]{
					Error: &common.ResponseError{
						Message: "ship offline",
					},
				})
				if err != nil {
					t.Fatalf("encode response: %v", err)
				}
			},
			wantErr: "telemetry response error: ship offline",
		},
		{
			name: "missing data",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				err := json.NewEncoder(w).Encode(common.Response[common.Telemetry]{})
				if err != nil {
					t.Fatalf("encode response: %v", err)
				}
			},
			wantErr: "telemetry response missing data",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.handler)
			defer server.Close()

			data, err := NewClient(time.Second).Get(t.Context(), server.URL)
			if err == nil {
				t.Fatal("expected error")
			}

			if got := err.Error(); !strings.Contains(got, tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, got)
			}
			event := Event{Telemetry: data, Error: fmt.Errorf("poll: %w", err)}
			if status := event.Status(); data != nil || !status.Online || status.Health != HealthError {
				t.Fatalf("got data=%+v status=%+v, want no data and ONLINE/ERROR", data, status)
			}
		})
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestClientTransportFailures(t *testing.T) {
	for _, tt := range []struct {
		name  string
		cause error
		want  Health
	}{
		{"deadline", context.DeadlineExceeded, HealthTimeout},
		{"network timeout", &net.OpError{Op: "dial", Err: syscall.ETIMEDOUT}, HealthTimeout},
		{"DNS", &net.DNSError{Name: "agent.invalid", IsNotFound: true}, HealthDNS},
		{"DNS timeout", &net.DNSError{Name: "agent.invalid", IsTimeout: true}, HealthTimeout},
		{"refused", &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}, HealthError},
		{"unreachable", &net.OpError{Op: "dial", Err: syscall.ENETUNREACH}, HealthError},
		{"canceled", context.Canceled, HealthError},
		{"misleading error text", errors.New("DNS timeout"), HealthError},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := NewClient(time.Second)
			client.httpClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
				return nil, fmt.Errorf("transport: %w", tt.cause)
			})
			data, err := client.Get(t.Context(), "http://agent.invalid")
			if data != nil || !errors.Is(err, tt.cause) {
				t.Fatalf("expected wrapped transport failure, got data=%+v err=%v", data, err)
			}
			status := (Event{Error: err}).Status()
			if status.Online || status.Health != tt.want {
				t.Fatalf("got %+v, want offline with health %v", status, tt.want)
			}
		})
	}
}

func TestClientTimeoutAfterResponseHeaders(t *testing.T) {
	guard, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Errorf("flush headers: %v", err)
			return
		}
		select {
		case <-r.Context().Done():
		case <-guard.Done():
		}
	}))
	t.Cleanup(server.Close)

	data, err := NewClient(time.Second).Get(t.Context(), server.URL)
	if data != nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected wrapped body timeout, got data=%+v err=%v", data, err)
	}
	if status := (Event{Error: err}).Status(); !status.Online || status.Health != HealthTimeout {
		t.Fatalf("status = %+v, want ONLINE/TIMEOUT", status)
	}
}
