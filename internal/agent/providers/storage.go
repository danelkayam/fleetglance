package providers

import (
	"fleetglance/internal/common"

	"github.com/rs/zerolog/log"
	"github.com/shirou/gopsutil/v4/disk"
)

func (p *provider) getStorage() *common.Storage {
	usage, err := disk.Usage("/")
	if err != nil {
		log.Warn().Err(err).Msg("Failed collecting storage telemetry")
		return nil
	}

	return &common.Storage{
		UsedBytes:    int64(usage.Used),
		TotalBytes:   int64(usage.Total),
		UsagePercent: roundPercent(usage.UsedPercent),
	}
}
