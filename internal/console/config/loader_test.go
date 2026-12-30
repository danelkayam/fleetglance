package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadFleet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fleetglance.yaml")
	data := []byte(`version: 1
ships:
  donnager:
    url: http://donnager:9800
  nostromo:
    url: https://nostromo:9800
`)

	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	fleet, err := LoadFleet(path)
	if err != nil {
		t.Fatalf("load fleet: %v", err)
	}

	if fleet.Version != 1 {
		t.Fatalf("expected version 1, got %d", fleet.Version)
	}

	if got := fleet.Ships["donnager"].URL; got != "http://donnager:9800" {
		t.Fatalf("expected donnager url, got %q", got)
	}

	if got := fleet.Ships["nostromo"].URL; got != "https://nostromo:9800" {
		t.Fatalf("expected nostromo url, got %q", got)
	}
}

func TestLoadFleetInvalidYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fleetglance.yaml")
	data := []byte(`version: 1
ships:
  donnager:
    url: [not closed
`)

	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	_, err := LoadFleet(path)
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "parse fleet config") {
		t.Fatalf("expected parse error, got %q", err.Error())
	}
}

func TestLoadFleetRejectsUnknownFieldsAndInvalidDocuments(t *testing.T) {
	const valid = "version: 1\nships:\n  alpha:\n    url: http://alpha:9800\n"
	for _, tt := range []struct {
		name      string
		data      string
		wantErr   string
		wantCause bool
	}{
		{"unknown fleet field", valid + "timeuot: 4s\n", "field timeuot not found", true},
		{"unknown ship field", valid + "    label: backup\n", "field label not found", true},
		{"two fleets", valid + "---\n" + valid, "multiple YAML documents", false},
		{"empty second document", valid + "---\n", "multiple YAML documents", false},
		{"malformed second document", valid + "---\nships: [broken\n", "yaml: line", true},
		{"no document", "# comments only\n", "missing YAML document", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "fleetglance.yaml")
			if err := os.WriteFile(path, []byte(tt.data), 0o600); err != nil {
				t.Fatalf("write config: %v", err)
			}

			fleet, err := LoadFleet(path)
			if err == nil || fleet != nil {
				t.Fatalf("expected a load error and no fleet, got fleet=%+v err=%v", fleet, err)
			}
			for _, want := range []string{"parse fleet config", path, tt.wantErr} {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("expected error containing %q, got %v", want, err)
				}
			}
			if tt.wantCause && errors.Unwrap(err) == nil {
				t.Fatalf("expected wrapped decoder error, got %v", err)
			}
		})
	}
}

func TestLoadFleetAcceptsSingleDocumentWithComments(t *testing.T) {
	const data = `# Fleet configuration
---
version: 1
pull_interval: 7s # custom polling interval
ships:
  "rack one.local":
    url: https://agent:9800
  timeout: {url: http://backup:9800}
...
# End of fleet
`
	path := filepath.Join(t.TempDir(), "fleetglance.yaml")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	fleet, err := LoadFleet(path)
	if err != nil {
		t.Fatalf("load fleet: %v", err)
	}
	if fleet.PullInterval != 7*time.Second || fleet.Timeout != 2*time.Second {
		t.Fatalf("unexpected durations: pull_interval=%v timeout=%v", fleet.PullInterval, fleet.Timeout)
	}
	if fleet.Ships["rack one.local"].URL != "https://agent:9800" || fleet.Ships["timeout"].URL != "http://backup:9800" {
		t.Fatalf("unexpected ships: %+v", fleet.Ships)
	}
}

func TestLoadFleetDurations(t *testing.T) {
	tests := []struct {
		name         string
		settings     string
		wantInterval time.Duration
		wantTimeout  time.Duration
	}{
		{"omitted", "", 5 * time.Second, 2 * time.Second},
		{"explicit zeros", "pull_interval: 0s\ntimeout: 0s", 5 * time.Second, 2 * time.Second},
		{"positive", "pull_interval: 10s\ntimeout: 3s", 10 * time.Second, 3 * time.Second},
		{"sub-second", "pull_interval: 500ms\ntimeout: 125ms", 500 * time.Millisecond, 125 * time.Millisecond},
		{"smallest positive", "pull_interval: 1ns\ntimeout: 1ns", time.Nanosecond, time.Nanosecond},
		{"interval only", "pull_interval: 7s", 7 * time.Second, 2 * time.Second},
		{"timeout only", "timeout: 1s", 5 * time.Second, time.Second},
		{"zero interval", "pull_interval: 0s\ntimeout: 1s", 5 * time.Second, time.Second},
		{"zero timeout", "pull_interval: 7s\ntimeout: 0s", 7 * time.Second, 2 * time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fleet, err := loadFleetWithDurations(t, tt.settings)
			if err != nil {
				t.Fatalf("load fleet: %v", err)
			}
			if fleet.PullInterval != tt.wantInterval || fleet.Timeout != tt.wantTimeout {
				t.Fatalf("got pull_interval=%v timeout=%v, want pull_interval=%v timeout=%v",
					fleet.PullInterval, fleet.Timeout, tt.wantInterval, tt.wantTimeout)
			}
		})
	}
}

func TestLoadFleetRejectsMalformedDurations(t *testing.T) {
	for _, field := range []string{"pull_interval", "timeout"} {
		t.Run(field, func(t *testing.T) {
			_, err := loadFleetWithDurations(t, field+": five seconds")
			if err == nil || !strings.Contains(err.Error(), "parse fleet config") {
				t.Fatalf("expected YAML parse error for %s, got %v", field, err)
			}
		})
	}
}

func loadFleetWithDurations(t *testing.T, settings string) (*Fleet, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fleetglance.yaml")
	data := "version: 1\n" + settings + "\nships:\n  donnager:\n    url: http://donnager:9800\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return LoadFleet(path)
}
