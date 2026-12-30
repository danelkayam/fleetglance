package components

import (
	"fleetglance/internal/common"
	"fleetglance/internal/console/engine"
	"time"
)

type Model struct {
	Width   int
	Height  int
	Now     time.Time
	Summary Summary
	Ships   []Ship
}

type Summary struct {
	HealthyShips      int
	TotalShips        int
	RunningContainers int
	TotalContainers   int
}

type Ship struct {
	Name      string
	Telemetry *common.Telemetry
	Status    engine.PollStatus
}
