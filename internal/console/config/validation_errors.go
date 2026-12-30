package config

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
)

type fleetValidationError struct {
	problems map[string]string
	cause    error
}

func (e *fleetValidationError) Error() string {
	var text strings.Builder
	text.WriteString("invalid fleet configuration:")
	for _, field := range slices.Sorted(maps.Keys(e.problems)) {
		fmt.Fprintf(&text, "\n  - %s %s", field, e.problems[field])
	}
	return text.String()
}

func (e *fleetValidationError) Unwrap() error {
	return e.cause
}

// Key messages by YAML path so each field gets one diagnostic.
func formatFleetValidationErrors(err error) map[string]string {
	problems := make(map[string]string)
	if err == nil {
		return problems
	}
	fields, ok := errors.AsType[validator.ValidationErrors](err)
	if !ok {
		problems["fleet"] = "could not be validated"
		return problems
	}

	for _, field := range fields {
		if field.Tag() == "notempty" && strings.HasPrefix(field.StructNamespace(), "Fleet.Ships[") {
			problems["ships"] = "must have non-empty ship names"
			continue
		}
		switch field.StructField() {
		case "Version":
			if field.Tag() == "required" {
				problems["version"] = "is required"
			} else {
				problems["version"] = fmt.Sprintf("must be %s, got %v", field.Param(), field.Value())
			}
		case "PullInterval":
			problems["pull_interval"] = fmt.Sprintf("must be zero or positive, got %v", field.Value())
		case "Timeout":
			problems["timeout"] = fmt.Sprintf("must be zero or positive, got %v", field.Value())
		case "Ships":
			problems["ships"] = "must contain at least one ship"
		case "URL":
			name := strings.TrimSuffix(strings.TrimPrefix(field.StructNamespace(), "Fleet.Ships["), "].URL")
			if field.Tag() == "required" {
				problems[shipURLField(name)] = "is required"
			} else {
				problems[shipURLField(name)] = "must be an absolute HTTP or HTTPS URL"
			}
		default:
			problems["fleet"] = "contains an invalid field"
		}
	}
	return problems
}

func shipURLField(name string) string {
	if name == "" || strings.ContainsAny(name, ".[] ") || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return fmt.Sprintf("ships[%q].url", name)
	}
	return "ships." + name + ".url"
}
