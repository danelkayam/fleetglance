package agent

import (
	"context"
	"errors"
	"fleetglance/internal/agent/providers"
	"fleetglance/internal/agent/routers"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog/log"
)

type Params struct {
	Port  int
	Debug bool
}

type Agent struct {
	server  *http.Server
	started atomic.Bool
}

func NewAgent(params Params) *Agent {
	router := routers.NewRouter(routers.Params{
		Debug:             params.Debug,
		TelemetryProvider: providers.New(),
	})

	return &Agent{
		server: &http.Server{
			Addr:              fmt.Sprintf(":%d", params.Port),
			Handler:           router,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       5 * time.Second,
			WriteTimeout:      5 * time.Second,
			IdleTimeout:       30 * time.Second,
		},
	}
}

// Start serves until shutdown or failure. Each agent can be started only once.
func (a *Agent) Start() error {
	if !a.started.CompareAndSwap(false, true) {
		return errors.New("agent already started")
	}

	log.Info().Str("addr", a.server.Addr).Msg("Starting agent...")

	err := a.server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return err
}

// Stop gracefully shuts down the server. It is safe to call repeatedly.
// If Stop precedes Start, ListenAndServe returns ErrServerClosed without binding.
func (a *Agent) Stop() error {
	log.Info().Msg("Stopping agent...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := a.server.Shutdown(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Stopping agent... FAILED")
		return err
	}

	log.Info().Msg("Stopping agent... DONE")

	return nil
}
