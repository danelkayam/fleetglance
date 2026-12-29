package providers

import (
	"context"
	"time"

	"fleetglance/internal/protocol"

	"github.com/moby/moby/client"
	"github.com/rs/zerolog/log"
)

const dockerTelemetryTimeout = time.Second

func (p *provider) getContainers(ctx context.Context) *protocol.Containers {
	// API negotiation and container listing share the same deadline.
	ctx, cancel := context.WithTimeout(ctx, dockerTelemetryTimeout)
	defer cancel()

	apiClient, err := client.New(
		client.WithHost(p.dockerHost),
		client.WithTimeout(dockerTelemetryTimeout),
	)
	if err != nil {
		log.Warn().Err(err).Msg("Failed collecting containers telemetry")
		return nil
	}
	defer func() {
		_ = apiClient.Close()
	}()

	result, err := apiClient.ContainerList(ctx, client.ContainerListOptions{
		All: true,
	})
	if err != nil {
		log.Warn().Err(err).Msg("Failed collecting containers telemetry")
		return nil
	}

	containers := &protocol.Containers{
		Total: len(result.Items),
	}
	for _, item := range result.Items {
		if item.State == "running" {
			containers.Running++
		}
	}

	return containers
}
