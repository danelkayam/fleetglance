package providers

import (
	"fleetglance/internal/common"

	"github.com/rs/zerolog/log"
	"github.com/shirou/gopsutil/v4/mem"
)

func (p *provider) getMemory() *common.Memory {
	vm, err := mem.VirtualMemory()
	if err != nil {
		log.Warn().Err(err).Msg("Failed collecting memory telemetry")
		return nil
	}

	return &common.Memory{
		UsedBytes:    int64(vm.Used),
		TotalBytes:   int64(vm.Total),
		UsagePercent: roundPercent(vm.UsedPercent),
	}
}
