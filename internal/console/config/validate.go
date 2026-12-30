package config

import (
	"errors"
	"fleetglance/internal/common"
	"fmt"
	"net/url"
	"strings"
)

// ValidateFleet checks the fleet and fills in zero polling durations on success.
func ValidateFleet(fleet *Fleet) error {
	if fleet == nil {
		return errors.New("fleet config is required")
	}

	if len(fleet.Ships) > MaxShips {
		// Report other fleet errors without traversing an oversized ship map.
		err := common.ValidateStructExcept(fleet, "Ships")
		problems := formatFleetValidationErrors(err)
		problems["ships"] = fmt.Sprintf("must contain at most %d ships", MaxShips)
		return &fleetValidationError{problems: problems, cause: err}
	}

	err := common.ValidateStruct(fleet)
	problems := formatFleetValidationErrors(err)
	checkBaseURLs(fleet.Ships, problems)
	if len(problems) > 0 {
		return &fleetValidationError{problems: problems, cause: err}
	}

	fleet.applyDefaults()
	return nil
}

func checkBaseURLs(ships map[string]Ship, problems map[string]string) {
	for name, ship := range ships {
		field := shipURLField(name)
		if _, invalid := problems[field]; invalid {
			continue
		}
		u, err := url.Parse(ship.URL)
		if err != nil || u.Hostname() == "" {
			problems[field] = "must have a hostname"
			continue
		}

		// The telemetry client appends the endpoint directly to the base URL.
		if (u.Path != "" && u.Path != "/") || strings.ContainsAny(ship.URL, "?#") {
			problems[field] = "must be an agent base URL without a path, query or fragment"
		}
	}
}
