package engine

import "fleetglance/internal/common"

type Event struct {
	ShipName  string
	Telemetry *common.Telemetry
	Error     error
}
