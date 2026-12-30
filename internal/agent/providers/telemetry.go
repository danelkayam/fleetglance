package providers

import (
	"context"
	"fleetglance/internal/common"
	"fleetglance/internal/version"
	"fmt"
	"time"

	"github.com/moby/moby/client"
)

type TelemetryProvider interface {
	GetTelemetry(ctx context.Context) (*common.Telemetry, error)
}

type provider struct {
	dockerHost string
}

func New() TelemetryProvider {
	return &provider{dockerHost: client.DefaultDockerHost}
}

// GetTelemetry returns the current agent telemetry.
func (p *provider) GetTelemetry(ctx context.Context) (*common.Telemetry, error) {
	return &common.Telemetry{
		AgentVersion:  fmt.Sprintf("%s-%s", version.Version, version.Commit),
		Timestamp:     time.Now(),
		UptimeSeconds: p.getUptimeSeconds(),
		CPU:           p.getCPU(),
		Memory:        p.getMemory(),
		Storage:       p.getStorage(),
		Containers:    p.getContainers(ctx),
	}, nil
}
