package common

import (
	"errors"
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// LoadParams parses the environment. Callers apply any flag overrides before validation.
func LoadParams[P any]() (*P, error) {
	// Optional local development file.
	// Missing .env should not fail the service.
	if err := godotenv.Load(".env"); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("failed to load .env file")
		}
	}

	params, err := env.ParseAs[P]()
	if err != nil {
		return nil, fmt.Errorf("parse env: %w", err)
	}

	return &params, nil
}
