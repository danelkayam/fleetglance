package common

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// LoadParams parses the environment. Callers apply any flag overrides before validation.
func LoadParams[P any]() (*P, error) {
	// Optional local development file.
	// Missing .env should not fail the service.
	_ = godotenv.Load(".env")

	params, err := env.ParseAs[P]()
	if err != nil {
		return nil, fmt.Errorf("parse env: %w", err)
	}

	return &params, nil
}
