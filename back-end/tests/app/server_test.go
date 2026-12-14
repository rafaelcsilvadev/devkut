package app_test

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"strings"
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
	// QAH-07
	if srv.MaxHeaderBytes != 16384 {
		t.Errorf("MaxHeaderBytes = %d, want 16384", srv.MaxHeaderBytes)
	}
}

// QAH-07: oversized headers get 431 and never reach the handler; normal and
// near-limit headers pass, on a public and an authenticated-style route alike.
func TestServerCapsHeaderSize(t *testing.T) {
	var routed atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { routed.Add(1) })
	mux.HandleFunc("/posts", func(w http.ResponseWriter, r *http.Request) { routed.Add(1) })
	srv := app.NewServer("", mux, app.DefaultTimeouts)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })

	get := func(path string, headerBytes int) int {
		req, err := http.NewRequest("GET", "http://"+ln.Addr().String()+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer x")
		if headerBytes > 0 {
			req.Header.Set("X-Pad", strings.Repeat("a", headerBytes))
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}

	for _, path := range []string{"/healthz", "/posts"} {
		if got := get(path, 0); got != http.StatusOK {
			t.Errorf("%s normal request = %d, want 200", path, got)
		}
		if got := get(path, 15*1024); got != http.StatusOK {
			t.Errorf("%s 15 KiB header = %d, want 200", path, got)
		}
		before := routed.Load()
		if got := get(path, 24*1024); got != http.StatusRequestHeaderFieldsTooLarge {
			t.Errorf("%s 24 KiB header = %d, want 431", path, got)
		}
		if routed.Load() != before {
			t.Errorf("%s: oversized request reached the handler", path)
		}
	}
}

// QAH-07 edge case: the effective cutoff for request line plus headers is
// 16 KiB + 4 KiB of Go read slop = 20480 bytes: at the cutoff the request is
// served, one byte above it answers 431.
func TestServerHeaderCutoffIs20480Bytes(t *testing.T) {
	srv := app.NewServer("", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}), app.DefaultTimeouts)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })

	status := func(total int) int {
		const head = "GET /healthz HTTP/1.1\r\nHost: x\r\nX-Pad: "
		const tail = "\r\n\r\n"
		raw := head + strings.Repeat("a", total-len(head)-len(tail)) + tail
		conn, err := net.Dial("tcp", ln.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(3 * time.Second))
		if _, err := conn.Write([]byte(raw)); err != nil {
			t.Fatal(err)
		}
		resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
		if err != nil {
			t.Fatalf("%d bytes: %v", total, err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}

	if got := status(20480); got != http.StatusOK {
		t.Errorf("20480-byte header block = %d, want 200", got)
	}
	if got := status(20481); got != http.StatusRequestHeaderFieldsTooLarge {
		t.Errorf("20481-byte header block = %d, want 431", got)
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
