package cmd_test

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

var binPath string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "web-e2e")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	binPath = filepath.Join(dir, "web")
	build := exec.Command("go", "build", "-o", binPath, "devkurt/front-end/src/cmd/web")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build failed: %v\n%s", err, out)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

func startBinary(t *testing.T, env ...string) (*exec.Cmd, *bytes.Buffer) {
	t.Helper()
	cmd := exec.Command(binPath)
	cmd.Env = append(os.Environ(), env...)
	stderr := &bytes.Buffer{}
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	return cmd, stderr
}

func wait(cmd *exec.Cmd, d time.Duration) (int, bool) {
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if ee, ok := errors.AsType[*exec.ExitError](err); ok {
			return ee.ExitCode(), true
		}
		return 0, true
	case <-time.After(d):
		return -1, false
	}
}

func TestInvalidAPIURLExitsOneAndNothingListens(t *testing.T) {
	port := freePort(t)
	cmd, stderr := startBinary(t, "PORT="+port, "API_URL=ftp://x")

	code, exited := wait(cmd, 10*time.Second)
	if !exited {
		cmd.Process.Kill()
		t.Fatal("binary did not exit on invalid API_URL")
	}
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "API_URL") {
		t.Errorf("stderr = %q, want it to mention API_URL", stderr.String())
	}
	if conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", port), 200*time.Millisecond); err == nil {
		conn.Close()
		t.Error("something is listening on the port after a config error")
	}
}

func TestInvalidCookieSecureExitsOneAndNothingListens(t *testing.T) {
	port := freePort(t)
	cmd, stderr := startBinary(t, "PORT="+port, "API_URL=http://localhost:8080", "COOKIE_SECURE=maybe")

	code, exited := wait(cmd, 10*time.Second)
	if !exited {
		cmd.Process.Kill()
		t.Fatal("binary did not exit on invalid COOKIE_SECURE")
	}
	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "COOKIE_SECURE") {
		t.Errorf("stderr = %q, want it to mention COOKIE_SECURE", stderr.String())
	}
	if conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", port), 200*time.Millisecond); err == nil {
		conn.Close()
		t.Error("something is listening on the port after a config error")
	}
}

func TestValidStartAnswersHealthz(t *testing.T) {
	port := freePort(t)
	cmd, _ := startBinary(t, "PORT="+port, "API_URL=http://localhost:8080")
	t.Cleanup(func() { cmd.Process.Kill() })

	deadline := time.Now().Add(5 * time.Second)
	var status int
	for time.Now().Before(deadline) {
		resp, err := http.Get("http://127.0.0.1:" + port + "/healthz")
		if err == nil {
			resp.Body.Close()
			status = resp.StatusCode
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if status != http.StatusOK {
		t.Fatalf("/healthz status = %d, want 200", status)
	}
}

func TestShutdownSignalExitsZeroWithinTenSeconds(t *testing.T) {
	for _, sig := range []os.Signal{syscall.SIGTERM, os.Interrupt} {
		t.Run(sig.String(), func(t *testing.T) { shutdownOn(t, sig) })
	}
}

func shutdownOn(t *testing.T, sig os.Signal) {
	t.Helper()
	port := freePort(t)
	cmd, _ := startBinary(t, "PORT="+port, "API_URL=http://localhost:8080")

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := http.Get("http://127.0.0.1:" + port + "/healthz"); err == nil {
			resp.Body.Close()
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	if err := cmd.Process.Signal(sig); err != nil {
		t.Fatal(err)
	}
	code, exited := wait(cmd, 10*time.Second)
	if !exited {
		cmd.Process.Kill()
		t.Fatalf("binary did not exit within 10s of %v", sig)
	}
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
}
