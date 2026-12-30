package config

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
)

func TestValidateFleetRejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name    string
		fleet   *Fleet
		wantErr string
		wantTag string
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
			wantErr: "version must be 1, got 2",
		},
		{
			name: "empty ships",
			fleet: &Fleet{
				Version:      1,
				PullInterval: defaultPullInterval,
				Timeout:      defaultTimeout,
				Ships:        map[string]Ship{},
			},
			wantErr: "Fleet.Ships",
			wantTag: "min",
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
			wantErr: "Fleet.Ships[donnager].URL",
			wantTag: "required",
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
			wantErr: "Fleet.Ships[donnager].URL",
			wantTag: "http_url",
		},
		{
			name:    "too many ships",
			fleet:   testFleetWithShips(MaxShips + 1),
			wantErr: fmt.Sprintf("ships must contain at most %d ships", MaxShips),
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
			wantErr: "ships.donnager.url must be an agent base URL without a path, query or fragment",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateFleet(tt.fleet)
			if err == nil {
				t.Fatal("expected error")
			}

			if tt.wantTag != "" {
				requireFieldError(t, err, tt.wantErr, tt.wantTag)
			} else if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestValidateFleetAtShipLimit(t *testing.T) {
	fleet := testFleetWithShips(MaxShips)
	if err := ValidateFleet(fleet); err != nil {
		t.Fatalf("validate %d ships: %v", MaxShips, err)
	}

	fleet.Ships["shipa"] = Ship{URL: "http://shipa:9800/api/telemetry"}
	if err := ValidateFleet(fleet); err == nil || !strings.Contains(err.Error(), "ships.shipa.url") {
		t.Fatalf("expected base URL validation at the ship limit, got %v", err)
	}
}

func TestValidateFleetShipNames(t *testing.T) {
	for _, tt := range []struct {
		name  string
		key   string
		valid bool
	}{
		{"empty", "", false},
		{"spaces", "   ", false},
		{"mixed whitespace", "\t\n\u2003", false},
		{"ordinary name", "rack-1", true},
		{"internal spaces", "rack one", true},
		{"surrounding spaces", " rack one ", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fleet := &Fleet{
				Version: 1,
				Ships:   map[string]Ship{tt.key: {URL: "https://agent:9800"}},
			}
			err := ValidateFleet(fleet)
			if !tt.valid {
				requireFieldError(t, err, "Fleet.Ships["+tt.key+"]", "notempty")
				return
			}
			if err != nil {
				t.Fatalf("validate ship name: %v", err)
			}
			if _, ok := fleet.Ships[tt.key]; !ok {
				t.Fatalf("ship name %q was changed", tt.key)
			}
		})
	}
}

func TestValidateFleetRejectsNonBaseURLs(t *testing.T) {
	for _, raw := range []string{
		"ftp://ship:9800",
		"http:///missing-host",
		"http://:9800",
		"http://ship:9800/other",
		"https://ship:9800/?debug=true",
		"https://ship:9800#section",
		"http://ship:9800?",
		"http://ship:9800/#",
	} {
		t.Run(raw, func(t *testing.T) {
			fleet := testFleetWithShips(1)
			fleet.Ships["ship-b"] = Ship{URL: raw}
			if err := ValidateFleet(fleet); err == nil || !strings.Contains(err.Error(), "ship-b") {
				t.Fatalf("expected error identifying the invalid ship for %q, got %v", raw, err)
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
		{"negative interval", "pull_interval: -1s", []string{"PullInterval"}},
		{"negative timeout", "timeout: -1ms", []string{"Timeout"}},
		{"negative interval with zero timeout", "pull_interval: -1ns\ntimeout: 0s", []string{"PullInterval"}},
		{"zero interval with negative timeout", "pull_interval: 0s\ntimeout: -1ns", []string{"Timeout"}},
		{"both negative", "pull_interval: -5s\ntimeout: -2s", []string{"PullInterval", "Timeout"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fleet, err := loadFleetWithDurations(t, tt.settings)
			if err != nil {
				t.Fatalf("load fleet: %v", err)
			}
			err = ValidateFleet(fleet)
			if len(tt.fields) == 0 && err != nil {
				t.Fatalf("validate loaded fleet: %v", err)
			}
			for _, field := range tt.fields {
				requireFieldError(t, err, "Fleet."+field, "min")
			}
		})
	}
}

func TestValidateFleetDefaultsZeroDurations(t *testing.T) {
	for _, tt := range []struct {
		name         string
		interval     time.Duration
		timeout      time.Duration
		wantInterval time.Duration
		wantTimeout  time.Duration
	}{
		{"zero interval", 0, time.Second, 5 * time.Second, time.Second},
		{"zero timeout", time.Second, 0, time.Second, 2 * time.Second},
		{"both zero", 0, 0, 5 * time.Second, 2 * time.Second},
		{"both positive", time.Nanosecond, time.Minute, time.Nanosecond, time.Minute},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fleet := testFleetWithShips(1)
			fleet.PullInterval = tt.interval
			fleet.Timeout = tt.timeout
			if err := ValidateFleet(fleet); err != nil {
				t.Fatalf("validate fleet: %v", err)
			}
			if fleet.PullInterval != tt.wantInterval || fleet.Timeout != tt.wantTimeout {
				t.Fatalf("got pull_interval=%v timeout=%v, want pull_interval=%v timeout=%v",
					fleet.PullInterval, fleet.Timeout, tt.wantInterval, tt.wantTimeout)
			}
		})
	}
}

func TestValidateFleetRejectsNegativeDurations(t *testing.T) {
	tests := []struct {
		name     string
		interval time.Duration
		timeout  time.Duration
		fields   []string
	}{
		{"negative interval", -time.Nanosecond, time.Second, []string{"PullInterval"}},
		{"negative timeout", time.Second, -time.Nanosecond, []string{"Timeout"}},
		{"both negative", -time.Second, -time.Second, []string{"PullInterval", "Timeout"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fleet := testFleetWithShips(1)
			fleet.PullInterval = tt.interval
			fleet.Timeout = tt.timeout
			err := ValidateFleet(fleet)
			for _, field := range tt.fields {
				requireFieldError(t, err, "Fleet."+field, "min")
			}
		})
	}
}

func requireFieldError(t *testing.T, err error, field, tag string) {
	t.Helper()
	if validationErrors, ok := errors.AsType[validator.ValidationErrors](err); ok {
		for _, failure := range validationErrors {
			if failure.Namespace() == field && failure.Tag() == tag {
				return
			}
		}
	}
	t.Fatalf("expected %s to fail %q validation, got %v", field, tag, err)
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
