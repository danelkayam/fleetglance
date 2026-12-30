package main

import (
	"bytes"
	"context"
	"errors"
	"fleetglance/internal/version"
	"os"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func TestLoadParamsRequiresConfigPath(t *testing.T) {
	withoutDotEnv(t)
	t.Setenv("FLEETGLANCE_CONFIG_PATH", "")

	cmd := newCommand(&bytes.Buffer{}, &bytes.Buffer{}, func(*Params) error {
		return errors.New("runtime should not start")
	})
	err := cmd.Run(context.Background(), []string{"fleetglance-console"})
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "fleet config path is required") {
		t.Fatalf("expected config path error, got %q", err.Error())
	}
}

func TestLoadParamsUsesEnvConfigPath(t *testing.T) {
	withoutDotEnv(t)
	t.Setenv("FLEETGLANCE_CONFIG_PATH", "env.yaml")

	var params *Params
	cmd := newCommand(&bytes.Buffer{}, &bytes.Buffer{}, func(got *Params) error {
		params = got
		return nil
	})

	if err := cmd.Run(context.Background(), []string{"fleetglance-console"}); err != nil {
		t.Fatalf("run command: %v", err)
	}
	if params == nil {
		t.Fatal("expected runtime to receive params")
	}
	if params.ConfigPath != "env.yaml" {
		t.Fatalf("expected env config path, got %q", params.ConfigPath)
	}
}

func TestLoadParamsFlagConfigPath(t *testing.T) {
	for _, tt := range []struct {
		name string
		path string
	}{
		{"flag only", ""},
		{"flag overrides env", "env.yaml"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			withoutDotEnv(t)
			t.Setenv("FLEETGLANCE_CONFIG_PATH", tt.path)

			var path string
			cmd := newCommand(&bytes.Buffer{}, &bytes.Buffer{}, func(got *Params) error {
				path = got.ConfigPath
				return nil
			})
			if err := cmd.Run(t.Context(), []string{"fleetglance-console", "-f", "flag.yaml"}); err != nil {
				t.Fatalf("run command: %v", err)
			}
			if path != "flag.yaml" {
				t.Fatalf("expected flag config path, got %q", path)
			}
		})
	}
}

func TestCommandRejectsInvalidLogFormatWithConfigFlag(t *testing.T) {
	withoutDotEnv(t)
	t.Setenv("FLEETGLANCE_CONFIG_PATH", "")
	t.Setenv("LOG_FORMAT", "invalid")
	cmd := newCommand(&bytes.Buffer{}, &bytes.Buffer{}, func(*Params) error {
		t.Fatal("runtime started with invalid parameters")
		return nil
	})
	err := cmd.Run(t.Context(), []string{"fleetglance-console", "-f", "flag.yaml"})
	if err == nil || !strings.Contains(err.Error(), "LogFormat") {
		t.Fatalf("expected log format error, got %v", err)
	}
}

func TestCommandPrintsVersionWithoutConfigPath(t *testing.T) {
	withoutDotEnv(t)
	t.Setenv("FLEETGLANCE_CONFIG_PATH", "")

	oldVersion := version.Version
	oldCommit := version.Commit
	oldBuiltAt := version.BuiltAt
	t.Cleanup(func() {
		version.Version = oldVersion
		version.Commit = oldCommit
		version.BuiltAt = oldBuiltAt
	})

	version.Version = "v1.2.3"
	version.Commit = "abc1234"
	version.BuiltAt = "2026-05-11T10:00:00Z"

	var out bytes.Buffer
	cmd := newCommand(&out, &bytes.Buffer{}, func(*Params) error {
		return errors.New("runtime should not start")
	})

	if err := cmd.Run(context.Background(), []string{"fleetglance-console", "--version"}); err != nil {
		t.Fatalf("run command: %v", err)
	}

	want := "Fleetglance Console\nversion=v1.2.3\ncommit=abc1234\nbuilt_at=2026-05-11T10:00:00Z\n"
	if out.String() != want {
		t.Fatalf("expected version output %q, got %q", want, out.String())
	}
}

func TestCommandRejectsInvalidFlag(t *testing.T) {
	withoutDotEnv(t)

	cmd := newCommand(&bytes.Buffer{}, &bytes.Buffer{}, func(*Params) error {
		return errors.New("runtime should not start")
	})
	err := cmd.Run(context.Background(), []string{"fleetglance-console", "--unknown"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestStartConsoleReturnsConfigLoadError(t *testing.T) {
	withoutDotEnv(t)

	err := startConsole(&Params{
		ConfigPath: "missing.yaml",
		LogFormat:  "json",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "load fleet config") {
		t.Fatalf("expected load fleet config error, got %q", err.Error())
	}
}

func TestStartConsoleReturnsFleetValidationErrorsOnce(t *testing.T) {
	t.Chdir(t.TempDir())
	const data = `version: 1
pull_interval: -5s
ships:
  donnager:
    url: ftp://donnager:9800
  nostromo: {}
`
	if err := os.WriteFile("fleet.yaml", []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}

	var logs bytes.Buffer
	original := log.Logger
	log.Logger = zerolog.New(&logs)
	t.Cleanup(func() { log.Logger = original })

	err := startConsole(&Params{ConfigPath: "fleet.yaml", LogFormat: "json"})
	const want = `invalid fleet configuration:
  - pull_interval must be zero or positive, got -5s
  - ships.donnager.url must be an absolute HTTP or HTTPS URL
  - ships.nostromo.url is required`
	if err == nil || err.Error() != want {
		t.Fatalf("got:\n%v\nwant:\n%s", err, want)
	}
	if strings.Contains(logs.String(), "invalid fleet configuration") {
		t.Fatalf("validation errors also logged: %s", logs.String())
	}
}

func withoutDotEnv(t *testing.T) {
	t.Helper()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}

	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatalf("change working directory: %v", err)
	}

	t.Cleanup(func() {
		if err := os.Chdir(wd); err != nil {
			t.Fatalf("restore working directory: %v", err)
		}
	})
}
