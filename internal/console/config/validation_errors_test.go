package config

import (
	"fmt"
	"testing"
	"time"
)

func TestFleetValidationMessages(t *testing.T) {
	oversized := testFleetWithShips(MaxShips + 1)
	oversized.Ships["shipa"] = Ship{}

	for _, tt := range []struct {
		name  string
		fleet *Fleet
		want  string
	}{
		{
			"missing version",
			&Fleet{Ships: testFleetWithShips(1).Ships},
			"version is required",
		},
		{
			"negative version",
			&Fleet{Version: -1, Ships: testFleetWithShips(1).Ships},
			"version must be 1, got -1",
		},
		{
			"missing ships",
			&Fleet{Version: 1},
			"ships must contain at least one ship",
		},
		{
			"empty ships",
			testFleetWithShips(0),
			"ships must contain at least one ship",
		},
		{
			"too many ships",
			oversized,
			fmt.Sprintf("ships must contain at most %d ships", MaxShips),
		},
		{
			"empty ship name",
			&Fleet{Version: 1, Ships: map[string]Ship{"": {URL: "https://agent"}}},
			"ships must have non-empty ship names",
		},
		{
			"whitespace-only ship name",
			&Fleet{Version: 1, Ships: map[string]Ship{" \t\u2003": {URL: "https://agent"}}},
			"ships must have non-empty ship names",
		},
		{
			"empty hostname",
			&Fleet{Version: 1, Ships: map[string]Ship{"server": {URL: "http://:9800"}}},
			"ships.server.url must have a hostname",
		},
		{
			"ship name with punctuation",
			&Fleet{Version: 1, Ships: map[string]Ship{"host.1[rack]": {}}},
			`ships["host.1[rack]"].url is required`,
		},
		{
			"ship name with line break",
			&Fleet{Version: 1, Ships: map[string]Ship{"host\n1": {URL: "https://host/other"}}},
			`ships["host\n1"].url must be an agent base URL without a path, query or fragment`,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateFleet(tt.fleet)
			if want := "invalid fleet configuration:\n  - " + tt.want; err == nil || err.Error() != want {
				t.Fatalf("got %v, want %q", err, want)
			}
		})
	}
}

func TestOversizedFleetReportsOtherFleetErrors(t *testing.T) {
	fleet := testFleetWithShips(MaxShips + 1)
	fleet.Version = 2
	fleet.Timeout = -time.Second
	fleet.Ships["shipa"] = Ship{}

	want := fmt.Sprintf(`invalid fleet configuration:
  - ships must contain at most %d ships
  - timeout must be zero or positive, got -1s
  - version must be 1, got 2`, MaxShips)
	err := ValidateFleet(fleet)
	if err == nil || err.Error() != want {
		t.Fatalf("got:\n%v\nwant:\n%s", err, want)
	}
	requireFieldError(t, err, "Fleet.Timeout", "min")
	requireFieldError(t, err, "Fleet.Version", "eq")
}

func TestFleetValidationAggregatesErrorsInYAMLPathOrder(t *testing.T) {
	fleet := &Fleet{
		Version:      2,
		PullInterval: -5 * time.Second,
		Timeout:      -time.Millisecond,
		Ships: map[string]Ship{
			"nostromo": {},
			"donnager": {URL: "ftp://donnager:9800"},
			"aurora":   {URL: "https://aurora:9800/api/telemetry"},
			"apollo":   {URL: "https://apollo:9800/"},
		},
	}
	const want = `invalid fleet configuration:
  - pull_interval must be zero or positive, got -5s
  - ships.aurora.url must be an agent base URL without a path, query or fragment
  - ships.donnager.url must be an absolute HTTP or HTTPS URL
  - ships.nostromo.url is required
  - timeout must be zero or positive, got -1ms
  - version must be 1, got 2`

	err := ValidateFleet(fleet)
	if err == nil || err.Error() != want {
		t.Fatalf("got:\n%v\nwant:\n%s", err, want)
	}
	requireFieldError(t, err, "Fleet.Ships[nostromo].URL", "required")
	requireFieldError(t, err, "Fleet.Ships[donnager].URL", "http_url")
	requireFieldError(t, err, "Fleet.Timeout", "min")
}
