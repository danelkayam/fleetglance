package providers

import (
	"context"
	"fleetglance/internal/protocol"
	"fleetglance/internal/version"
	"fmt"
	"time"

	"github.com/moby/moby/client"
)

type TelemetryProvider interface {
	GetTelemetry(ctx context.Context) (*protocol.Telemetry, error)
}

type provider struct {
	dockerHost string
}

func New() TelemetryProvider {
	return &provider{dockerHost: client.DefaultDockerHost}
}

// GetTelemetry returns the current agent telemetry.
func (p *provider) GetTelemetry(ctx context.Context) (*protocol.Telemetry, error) {
	return &protocol.Telemetry{
		AgentVersion:  fmt.Sprintf("%s-%s", version.Version, version.Commit),
		Timestamp:     time.Now(),
		UptimeSeconds: p.getUptimeSeconds(),
		CPU:           p.getCPU(),
		Memory:        p.getMemory(),
		Storage:       p.getStorage(),
		Containers:    p.getContainers(ctx),
	}, nil
}
