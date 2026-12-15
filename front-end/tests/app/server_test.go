package app_test

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"devkurt/front-end/src/app"
	"devkurt/front-end/src/shared/config"
)

func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

func startRun(t *testing.T, port string, opts ...app.Option) (cancel context.CancelFunc, done chan error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	cfg := config.Config{Port: port, APIURL: &url.URL{Scheme: "http", Host: "localhost:8080"}}
	done = make(chan error, 1)
	go func() { done <- app.Run(ctx, cfg, opts...) }()
	return cancel, done
}

func waitHealthy(t *testing.T, port string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%s/healthz", port))
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("server never became healthy")
}

func waitDone(t *testing.T, done chan error) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not return")
		return nil
	}
}

// FND-01: serves on the configured port.
func TestRunServesOnConfiguredPort(t *testing.T) {
	port := freePort(t)
	cancel, done := startRun(t, port)
	waitHealthy(t, port)

	resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%s/healthz", port))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
	cancel()
	waitDone(t, done)
}

// FND-04: cancelling ctx returns nil after a clean shutdown.
func TestRunReturnsNilOnCancel(t *testing.T) {
	port := freePort(t)
	cancel, done := startRun(t, port)
	waitHealthy(t, port)

	cancel()
	if err := waitDone(t, done); err != nil {
		t.Errorf("Run = %v, want nil", err)
	}
	if _, err := http.Get(fmt.Sprintf("http://127.0.0.1:%s/healthz", port)); err == nil {
		t.Error("server still accepts connections after shutdown")
	}
}

// FND-04: an in-flight request finishes before Run returns.
func TestRunFinishesInFlightRequest(t *testing.T) {
	port := freePort(t)
	started := make(chan struct{})
	release := make(chan struct{})
	slow := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusTeapot)
	})
	cancel, done := startRun(t, port, app.WithRoutes(map[string]http.Handler{"GET /slow": slow}))
	waitHealthy(t, port)

	status := make(chan int, 1)
	go func() {
		resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%s/slow", port))
		if err != nil {
			status <- -1
			return
		}
		resp.Body.Close()
		status <- resp.StatusCode
	}()
	<-started
	cancel()

	select {
	case err := <-done:
		t.Fatalf("Run returned %v while a request was in flight", err)
	case <-time.After(300 * time.Millisecond):
	}

	close(release)
	if got := <-status; got != http.StatusTeapot {
		t.Errorf("in-flight status = %d, want 418", got)
	}
	if err := waitDone(t, done); err != nil {
		t.Errorf("Run = %v, want nil", err)
	}
}

// FND-01: a busy port makes Run return an error.
func TestRunErrorsOnBusyPort(t *testing.T) {
	l, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	port := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)

	_, done := startRun(t, port)
	err = waitDone(t, done)
	if err == nil {
		t.Fatal("Run = nil, want an error for a busy port")
	}
	if errors.Is(err, http.ErrServerClosed) {
		t.Errorf("Run = %v, want a listen error", err)
	}
}
