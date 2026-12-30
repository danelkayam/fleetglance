package providers

import (
	"errors"
	"testing"
)

func TestUptimeTelemetry(t *testing.T) {
	if got := uptimeTelemetry(0, errors.New("uptime unavailable")); got != nil {
		t.Fatalf("collection failure returned %+v, want nil", got)
	}

	for _, seconds := range []uint64{0, 123} {
		if got := uptimeTelemetry(seconds, nil); got == nil || got.Seconds != int64(seconds) {
			t.Fatalf("successful collection returned %+v, want %d seconds", got, seconds)
		}
	}
}
