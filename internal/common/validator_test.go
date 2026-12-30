package common

import (
	"errors"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestNotEmpty(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value any
		valid bool
	}{
		{"string", " rack one ", true},
		{"empty string", "", false},
		{"whitespace", " \t\n\u00a0", false},
		{"slice", []int{0}, true},
		{"empty slice", []int{}, false},
		{"nil slice", []int(nil), false},
		{"array", [1]int{}, true},
		{"empty array", [0]int{}, false},
		{"map", map[string]int{"a": 0}, true},
		{"empty map", map[string]int{}, false},
		{"nil map", map[string]int(nil), false},
		{"unsupported type", 1, false},
		{"nil", nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			input := struct {
				Value any `validate:"notempty"`
			}{Value: tt.value}
			err := ValidateStruct(input)
			if tt.valid {
				if err != nil {
					t.Fatalf("validate non-empty value: %v", err)
				}
				return
			}
			fields, ok := errors.AsType[validator.ValidationErrors](err)
			if !ok || len(fields) != 1 || fields[0].Tag() != "notempty" {
				t.Fatalf("expected a notempty validation error, got %v", err)
			}
		})
	}
}

func TestValidateStructExcept(t *testing.T) {
	type params struct {
		Name string `validate:"required"`
		Port int    `validate:"min=1"`
	}

	if err := ValidateStructExcept(params{Port: 9800}, "Name"); err != nil {
		t.Fatalf("validate with name excluded: %v", err)
	}
	err := ValidateStructExcept(params{}, "Name")
	fields, ok := errors.AsType[validator.ValidationErrors](err)
	if !ok || len(fields) != 1 || fields[0].StructField() != "Port" {
		t.Fatalf("expected only the port error, got %v", err)
	}
}
