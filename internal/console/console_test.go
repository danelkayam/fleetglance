package console

import (
	"fleetglance/internal/console/config"
	"fleetglance/internal/console/engine"
	"io"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

const lifecycleTimeout = 3 * time.Second

func testFleetWithShips(count int) *config.Fleet {
	ships := make(map[string]config.Ship, count)
	for i := range count {
		name := "ship" + string(rune('a'+i))
		ships[name] = config.Ship{URL: "http://" + name + ":9800"}
	}

	return &config.Fleet{
		Version:      1,
		PullInterval: 5 * time.Second,
		Timeout:      2 * time.Second,
		Ships:        ships,
	}
}

func TestNewConsoleCreatesEngine(t *testing.T) {
	c := NewConsole(testFleetWithShips(1))
	if c == nil {
		t.Fatal("console should be created")
	}
	if c.engine == nil {
		t.Fatal("engine should be constructed")
	}
}

func TestConsoleStartStops(t *testing.T) {
	c := NewConsole(&config.Fleet{
		Version:      1,
		PullInterval: 5 * time.Second,
		Timeout:      2 * time.Second,
		Ships: map[string]config.Ship{
			"donnager": {URL: "http://donnager:9800"},
		},
	})
	fakeEngine := &fakeEngine{
		events:  make(chan engine.Event),
		started: make(chan struct{}),
	}
	c.engine = fakeEngine
	c.programOptions = quietProgramOptions()

	errChan := make(chan error, 1)
	go func() {
		errChan <- c.Start()
	}()

	select {
	case err := <-errChan:
		t.Fatalf("start returned before stop: %v", err)
	case <-fakeEngine.started:
	case <-time.After(lifecycleTimeout):
		stopConsole(t, c)
		t.Fatal("engine was not started")
	}

	stopConsole(t, c)
	stopConsole(t, c)

	select {
	case err := <-errChan:
		if err != nil {
			t.Fatalf("start failed: %v", err)
		}
	case <-time.After(lifecycleTimeout):
		t.Fatal("start did not stop")
	}
}

func TestStopBeforeStart(t *testing.T) {
	c := NewConsole(testFleetWithShips(1))
	stopConsole(t, c)
	if err := c.Start(); err == nil {
		t.Fatal("stopped console must be single-use")
	}
}

func stopConsole(t *testing.T, c *Console) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- c.Stop() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("stop console: %v", err)
		}
	case <-time.After(lifecycleTimeout):
		t.Fatal("console stop did not return")
	}
}

type fakeEngine struct {
	events  chan engine.Event
	started chan struct{}
	once    sync.Once
}

func (f *fakeEngine) Start() (<-chan engine.Event, error) {
	close(f.started)
	return f.events, nil
}

func (f *fakeEngine) Stop() error {
	f.once.Do(func() {
		close(f.events)
	})
	return nil
}

func quietProgramOptions() []tea.ProgramOption {
	return []tea.ProgramOption{
		tea.WithInput(nil),
		tea.WithOutput(io.Discard),
		tea.WithoutRenderer(),
		tea.WithoutSignalHandler(),
		tea.WithoutSignals(),
	}
}
