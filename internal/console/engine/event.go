package engine

import (
	"context"
	"errors"
	"net"

	"fleetglance/internal/common"
)

type Event struct {
	ShipName  string
	Telemetry *common.Telemetry
	Error     error
}

type Health uint8

const (
	HealthPending Health = iota
	HealthOK
	HealthTimeout
	HealthDNS
	HealthError
)

// PollStatus separates endpoint reachability from telemetry health.
// Its zero value represents a ship awaiting its first completed poll.
type PollStatus struct {
	Online bool
	Health Health
}

func (s PollStatus) Healthy() bool {
	return s.Online && s.Health == HealthOK
}

func (e Event) Status() PollStatus {
	if e.Error == nil && e.Telemetry != nil {
		return PollStatus{Online: true, Health: HealthOK}
	}

	_, online := errors.AsType[*responseError](e.Error)
	health := HealthError
	if isTimeout(e.Error) {
		health = HealthTimeout
	} else if _, dns := errors.AsType[*net.DNSError](e.Error); dns && !online {
		health = HealthDNS
	}
	return PollStatus{Online: online, Health: health}
}

func isTimeout(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	// A wrapping net.Error (such as url.Error) may not report a nested timeout.
	for ; err != nil; err = errors.Unwrap(err) {
		if networkErr, ok := err.(net.Error); ok && networkErr.Timeout() {
			return true
		}
	}
	return false
}
