package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"fleetglance/internal/common"
)

const telemetryPath = "/api/telemetry"

type Client struct {
	httpClient *http.Client
}

// responseError marks a failed poll that received an HTTP response.
type responseError struct {
	error
}

func (e *responseError) Unwrap() error { return e.error }

// Only the configured endpoint's response matters. The HTTP client parses
// Location before CheckRedirect and discards the response on a malformed URL.
type telemetryTransport struct{}

func (telemetryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	res, err := http.DefaultTransport.RoundTrip(req)
	if res != nil && res.StatusCode >= 300 && res.StatusCode < 400 {
		res.Header.Del("Location")
	}
	return res, err
}

func NewClient(timeout time.Duration) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout:   timeout,
			Transport: telemetryTransport{},
		},
	}
}

func (c *Client) Get(ctx context.Context, shipUrl string) (*common.Telemetry, error) {
	url := appendPath(shipUrl)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create telemetry request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get telemetry: %w", err)
	}
	defer func() {
		_ = res.Body.Close()
	}()

	data, err := decodeTelemetry(res)
	if err != nil {
		return nil, &responseError{err}
	}
	return data, nil
}

func decodeTelemetry(res *http.Response) (*common.Telemetry, error) {
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get telemetry: unexpected status %d", res.StatusCode)
	}

	var response common.Response[common.Telemetry]
	if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("decode telemetry response: %w", err)
	}

	if response.Error != nil {
		return nil, fmt.Errorf("telemetry response error: %s", response.Error.Message)
	}

	if response.Data == nil {
		return nil, fmt.Errorf("telemetry response missing data")
	}

	return response.Data, nil
}

func appendPath(raw string) string {
	if strings.HasSuffix(raw, telemetryPath) {
		return raw
	}

	return strings.TrimRight(raw, "/") + telemetryPath
}
