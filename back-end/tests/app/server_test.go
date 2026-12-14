package app_test

import (
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"devkurt/back-end/src/app"
)

func TestDefaultTimeouts(t *testing.T) {
	want := app.Timeouts{
		ReadHeader: 5 * time.Second,
		Read:       10 * time.Second,
		Write:      15 * time.Second,
		Idle:       60 * time.Second,
	}
	if app.DefaultTimeouts != want {
		t.Errorf("DefaultTimeouts = %+v, want %+v", app.DefaultTimeouts, want)
	}
}

func TestNewServerFields(t *testing.T) {
	h := http.NewServeMux()
	srv := app.NewServer(":8080", h, app.DefaultTimeouts)
	if srv.Addr != ":8080" {
		t.Errorf("Addr = %q, want :8080", srv.Addr)
	}
	if srv.Handler != h {
		t.Error("Handler is not the one passed in")
	}
	if srv.ReadHeaderTimeout != 5*time.Second {
		t.Errorf("ReadHeaderTimeout = %v, want 5s", srv.ReadHeaderTimeout)
	}
	if srv.ReadTimeout != 10*time.Second {
		t.Errorf("ReadTimeout = %v, want 10s", srv.ReadTimeout)
	}
	if srv.WriteTimeout != 15*time.Second {
		t.Errorf("WriteTimeout = %v, want 15s", srv.WriteTimeout)
	}
	if srv.IdleTimeout != 60*time.Second {
		t.Errorf("IdleTimeout = %v, want 60s", srv.IdleTimeout)
	}
}

func TestServerClosesStalledBody(t *testing.T) {
	// net/http calls the handler once headers arrive, so "the handler never
	// runs" means its work after reading the body never completes.
	var completed atomic.Bool
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.ReadAll(r.Body); err != nil {
			return
		}
		completed.Store(true)
	})
	timeouts := app.DefaultTimeouts
	timeouts.Read = 200 * time.Millisecond
	srv := app.NewServer("", h, timeouts)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_, err = conn.Write([]byte("POST / HTTP/1.1\r\nHost: x\r\nContent-Length: 100\r\n\r\n"))
	if err != nil {
		t.Fatal(err)
	}

	// The body never arrives: the server must close the connection on its own.
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, err := io.Copy(io.Discard, conn); err != nil {
		t.Fatalf("connection still open after Read timeout: %v", err)
	}
	if completed.Load() {
		t.Error("handler finished reading a stalled body")
	}
}
