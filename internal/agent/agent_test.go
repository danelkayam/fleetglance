package agent

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"syscall"
	"testing"
	"time"
)

func TestAgentGracefulShutdown(t *testing.T) {
	a, listening := loopbackAgent(t)
	entered := make(chan struct{})
	release := make(chan struct{})
	handler := a.server.Handler
	a.server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		select {
		case <-release:
			handler.ServeHTTP(w, r)
		case <-r.Context().Done():
		}
	})

	start := async(a.Start)
	addr := await(t, listening)
	request := async(func() error {
		client := http.Client{Timeout: 3 * time.Second}
		resp, err := client.Get("http://" + addr + "/healthz")
		if err != nil {
			return err
		}
		if err := resp.Body.Close(); err != nil {
			return err
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("healthz: %s", resp.Status)
		}
		return nil
	})
	await(t, entered)

	stop := async(a.Stop)
	// Serving ends when the listener closes, while Shutdown drains the request.
	if err := await(t, start); err != nil {
		t.Fatalf("start: %v", err)
	}
	select {
	case err := <-stop:
		t.Fatalf("stop returned with a request in flight: %v", err)
	default:
	}
	close(release)
	if err := await(t, request); err != nil {
		t.Fatalf("health request: %v", err)
	}
	if err := await(t, stop); err != nil {
		t.Fatalf("stop: %v", err)
	}
	assertListenerClosed(t, addr)
}

func TestAgentImmediateShutdown(t *testing.T) {
	a, listening := loopbackAgent(t)
	gate := make(chan struct{})
	start := async(func() error {
		<-gate
		return a.Start()
	})
	stop := async(func() error {
		<-gate
		return a.Stop()
	})
	close(gate)

	if err := await(t, stop); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if err := await(t, start); err != nil {
		t.Fatalf("start: %v", err)
	}
	select {
	case addr := <-listening:
		assertListenerClosed(t, addr)
	default:
		// Shutdown won before the listener was registered.
	}
}

func TestAgentStopBeforeStart(t *testing.T) {
	a, listening := loopbackAgent(t)
	for range 2 {
		if err := await(t, async(a.Stop)); err != nil {
			t.Fatalf("stop: %v", err)
		}
	}
	if err := await(t, async(a.Start)); err != nil {
		t.Fatalf("early shutdown: %v", err)
	}
	select {
	case addr := <-listening:
		t.Fatalf("started serving on %s after stop", addr)
	default:
	}
}

func TestAgentDuplicateStartAndConcurrentStops(t *testing.T) {
	a, listening := loopbackAgent(t)
	start := async(a.Start)
	addr := await(t, listening)
	if err := await(t, async(a.Start)); err == nil || err.Error() != "agent already started" {
		t.Fatalf("duplicate start: %v", err)
	}

	var stops [4]<-chan error
	for i := range stops {
		stops[i] = async(a.Stop)
	}
	for _, stop := range stops {
		if err := await(t, stop); err != nil {
			t.Fatalf("concurrent stop: %v", err)
		}
	}
	if err := await(t, start); err != nil {
		t.Fatalf("original start: %v", err)
	}
	assertListenerClosed(t, addr)
	if err := await(t, async(a.Start)); err == nil {
		t.Fatal("restart after shutdown succeeded")
	}
}

func TestAgentBindFailure(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := occupied.Close(); err != nil {
			t.Errorf("close occupied listener: %v", err)
		}
	})

	a, _ := loopbackAgent(t)
	a.server.Addr = occupied.Addr().String()
	if err := await(t, async(a.Start)); !errors.Is(err, syscall.EADDRINUSE) {
		t.Fatalf("start: %v, want address already in use", err)
	}
	if err := await(t, async(a.Stop)); err != nil {
		t.Fatalf("stop after bind failure: %v", err)
	}
	if err := await(t, async(a.Start)); err == nil || err.Error() != "agent already started" {
		t.Fatalf("duplicate start after bind failure: %v", err)
	}
}

func loopbackAgent(t *testing.T) (*Agent, <-chan string) {
	t.Helper()
	a := NewAgent(Params{})
	a.server.Addr = "127.0.0.1:0"
	listening := make(chan string, 1)
	a.server.BaseContext = func(l net.Listener) context.Context {
		listening <- l.Addr().String()
		return context.Background()
	}
	t.Cleanup(func() { _ = a.server.Close() })
	return a, listening
}

func assertListenerClosed(t *testing.T, addr string) {
	t.Helper()
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("rebind %s after shutdown: %v", addr, err)
	}
	_ = listener.Close()
}

func async(fn func() error) <-chan error {
	result := make(chan error, 1)
	go func() { result <- fn() }()
	return result
}

func await[T any](t *testing.T, result <-chan T) T {
	t.Helper()
	select {
	case value := <-result:
		return value
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for agent lifecycle")
		var zero T
		return zero
	}
}
