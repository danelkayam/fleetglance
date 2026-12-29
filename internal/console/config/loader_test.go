package config

import (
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
