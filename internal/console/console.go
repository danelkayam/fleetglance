package console

import (
	"errors"
	"sync"

	"fleetglance/internal/console/config"
	"fleetglance/internal/console/engine"
	"fleetglance/internal/console/ui"

	tea "charm.land/bubbletea/v2"
	"github.com/rs/zerolog/log"
)

type Console struct {
	fleet          *config.Fleet
	engine         engine.Engine
	program        *tea.Program
	programOptions []tea.ProgramOption

	mu       sync.Mutex
	stopped  bool
	done     chan struct{}
	stopOnce sync.Once
}

// NewConsole creates a single-use console runtime.
//
// A Console is expected to run through one Start/Stop lifecycle. Stop is safe
// to call more than once, but restarting requires creating a new Console.
func NewConsole(fleet *config.Fleet) *Console {
	return &Console{
		fleet:  fleet,
		engine: engine.New(fleet),
		programOptions: []tea.ProgramOption{
			tea.WithoutSignalHandler(),
		},
	}
}

// Start starts the engine and UI, and blocks until the UI exits or Stop is
// called.
func (c *Console) Start() error {
	log.Info().Msg("Starting console...")

	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		return errors.New("console already stopped")
	}
	events, err := c.engine.Start()
	if err != nil {
		c.mu.Unlock()
		log.Error().Err(err).Msg("Failed to start engine")
		return err
	}

	model := ui.NewModel(c.fleet)
	c.program = tea.NewProgram(model, c.programOptions...)
	c.done = make(chan struct{})
	defer close(c.done)
	c.mu.Unlock()

	go forwardEvents(c.program, events)
	log.Info().Msg("Starting console... DONE")

	_, err = c.program.Run()

	return err
}

// Stop stops the engine and unblocks Start. It is safe to call more than once.
func (c *Console) Stop() error {
	var err error

	c.stopOnce.Do(func() {
		log.Info().Msg("Stopping console...")

		c.mu.Lock()
		c.stopped = true
		program, done := c.program, c.done
		c.mu.Unlock()

		err = c.engine.Stop()
		if err != nil {
			log.Warn().Err(err).Msg("Failed to stop engine")
		}

		if program != nil {
			// Send also delivers a quit requested while Run is starting.
			program.Send(tea.Quit())
			<-done // Run restores the terminal before it returns.
		}

		log.Info().Msg("Stopping console... DONE")
	})

	return err
}

func forwardEvents(program *tea.Program, events <-chan engine.Event) {
	for event := range events {
		program.Send(ui.TelemetryEventMsg(event))
	}
}
