package common

import (
	"bytes"
	"testing"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func TestLoadParamsDefersValidation(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("TEST_CONFIG_PATH", "")
	type params struct {
		Path string `env:"TEST_CONFIG_PATH" validate:"required"`
	}

	p, err := LoadParams[params]()
	if err != nil {
		t.Fatalf("load params before flag overrides: %v", err)
	}
	p.Path = "flag.yaml"
	if err := ValidateStruct(p); err != nil {
		t.Fatalf("validate resolved params: %v", err)
	}
}

func TestValidateStructReturnsErrorWithoutLogging(t *testing.T) {
	var output bytes.Buffer
	original := log.Logger
	log.Logger = zerolog.New(&output)
	t.Cleanup(func() { log.Logger = original })

	type params struct {
		Port int `validate:"min=1"`
	}
	if err := ValidateStruct(params{}); err == nil {
		t.Fatal("expected validation error")
	}
	if output.Len() != 0 {
		t.Fatalf("unexpected validation log: %s", output.String())
	}
}
