package providers

// NewWithDockerHost lets external tests use the real provider with a local Docker substitute.
func NewWithDockerHost(host string) TelemetryProvider {
	return &provider{dockerHost: host}
}
