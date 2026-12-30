package providers

import (
	"fleetglance/internal/common"

	"github.com/rs/zerolog/log"
	"github.com/shirou/gopsutil/v4/host"
)

func (p *provider) getUptime() *common.Uptime {
	return uptimeTelemetry(host.Uptime())
}

func uptimeTelemetry(seconds uint64, err error) *common.Uptime {
	if err != nil {
		log.Warn().Err(err).Msg("Failed collecting uptime telemetry")
		return nil
	}

	return &common.Uptime{Seconds: int64(seconds)}
}
