package config

import (
	"strings"
	"testing"
	"time"
)

func TestValidateFleetRejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name    string
		fleet   *Fleet
		wantErr string
	}{
		{
			name:    "nil fleet",
			fleet:   nil,
			wantErr: "fleet config is required",
		},
		{
			name: "unsupported version",
			fleet: &Fleet{
				Version:      2,
				PullInterval: defaultPullInterval,
				Timeout:      defaultTimeout,
				Ships: map[string]Ship{
					"donnager": {URL: "http://donnager:9800"},
				},
			},
			wantErr: "unsupported fleet config version: 2",
		},
		{
			name: "empty ships",
			fleet: &Fleet{
				Version:      1,
				PullInterval: defaultPullInterval,
				Timeout:      defaultTimeout,
				Ships:        map[string]Ship{},
			},
			wantErr: "fleet must contain at least one ship",
		},
		{
			name: "missing ship url",
			fleet: &Fleet{
				Version:      1,
				PullInterval: defaultPullInterval,
				Timeout:      defaultTimeout,
				Ships: map[string]Ship{
					"donnager": {},
				},
			},
			wantErr: `ship "donnager" url is required`,
		},
		{
			name: "invalid ship url",
			fleet: &Fleet{
				Version:      1,
				PullInterval: defaultPullInterval,
				Timeout:      defaultTimeout,
				Ships: map[string]Ship{
					"donnager": {URL: "donnager:9800"},
				},
			},
			wantErr: `ship "donnager" url must be absolute http/https URL`,
		},
		{
			name:    "too many ships",
			fleet:   testFleetWithShips(MaxShips + 1),
			wantErr: "fleet supports at most 8 ships",
		},
		{
			name: "ship url with path",
			fleet: &Fleet{
				Version:      1,
				PullInterval: defaultPullInterval,
				Timeout:      defaultTimeout,
				Ships: map[string]Ship{
					"donnager": {URL: "http://donnager:9800/api/telemetry"},
				},
			},
			wantErr: `ship "donnager" url must be agent base URL without path`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateFleet(tt.fleet)
			if err == nil {
				t.Fatal("expected error")
			}

			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestValidateFleetAcceptsValidConfig(t *testing.T) {
	err := ValidateFleet(&Fleet{
		Version:      1,
		PullInterval: defaultPullInterval,
		Timeout:      defaultTimeout,
		Ships: map[string]Ship{
			"donnager": {URL: "http://donnager:9800"},
			"nostromo": {URL: "https://nostromo:9800/"},
		},
	})
	if err != nil {
		t.Fatalf("validate fleet: %v", err)
	}
}

func TestValidateFleetDurationsFromFile(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		fields   []string
	}{
		{"omitted", "", nil},
		{"explicit zeros", "pull_interval: 0s\ntimeout: 0s", nil},
		{"smallest positive", "pull_interval: 1ns\ntimeout: 1ns", nil},
		{"negative interval", "pull_interval: -1s", []string{"pull_interval"}},
		{"negative timeout", "timeout: -1ms", []string{"timeout"}},
		{"negative interval with zero timeout", "pull_interval: -1ns\ntimeout: 0s", []string{"pull_interval"}},
		{"zero interval with negative timeout", "pull_interval: 0s\ntimeout: -1ns", []string{"timeout"}},
		{"both negative", "pull_interval: -5s\ntimeout: -2s", []string{"pull_interval", "timeout"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fleet, err := loadFleetWithDurations(t, tt.settings)
			if err != nil {
				t.Fatalf("load fleet: %v", err)
			}
			err = ValidateFleet(fleet)
			if len(tt.fields) > 0 {
				requireDurationError(t, err, tt.fields...)
			} else if err != nil {
				t.Fatalf("validate loaded fleet: %v", err)
			}
		})
	}
}

func TestValidateFleetRejectsNonPositiveDurations(t *testing.T) {
	tests := []struct {
		name     string
		interval time.Duration
		timeout  time.Duration
		fields   []string
	}{
		{"zero interval", 0, time.Second, []string{"pull_interval"}},
		{"negative interval", -time.Nanosecond, time.Second, []string{"pull_interval"}},
		{"zero timeout", time.Second, 0, []string{"timeout"}},
		{"negative timeout", time.Second, -time.Nanosecond, []string{"timeout"}},
		{"both zero", 0, 0, []string{"pull_interval", "timeout"}},
		{"both negative", -time.Second, -time.Second, []string{"pull_interval", "timeout"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fleet := testFleetWithShips(1)
			fleet.PullInterval = tt.interval
			fleet.Timeout = tt.timeout
			requireDurationError(t, ValidateFleet(fleet), tt.fields...)
		})
	}
}

func requireDurationError(t *testing.T, err error, fields ...string) {
	t.Helper()
	// When both durations are invalid, either field may be reported first.
	if err != nil {
		for _, field := range fields {
			if strings.Contains(err.Error(), field+" must be positive") {
				return
			}
		}
	}
	t.Fatalf("expected an error identifying one of %v, got %v", fields, err)
}

func testFleetWithShips(count int) *Fleet {
	ships := make(map[string]Ship, count)
	for i := range count {
		name := "ship" + string(rune('a'+i))
		ships[name] = Ship{URL: "http://" + name + ":9800"}
	}

	return &Fleet{
		Version:      1,
		PullInterval: defaultPullInterval,
		Timeout:      defaultTimeout,
		Ships:        ships,
	}
}
