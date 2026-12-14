package httpx_test

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"devkurt/back-end/src/shared/httpx"
)

func readBodyThrough(t *testing.T, size int) (int, error) {
	t.Helper()
	var read int
	var readErr error
	handler := httpx.MaxBody(httpx.MaxBodyBytes)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		read, readErr = len(b), err
	}))
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(make([]byte, size)))
	handler.ServeHTTP(httptest.NewRecorder(), req)
	return read, readErr
}

func TestMaxBodyBytesIsOneMiB(t *testing.T) {
	if httpx.MaxBodyBytes != 1048576 {
		t.Fatalf("MaxBodyBytes = %d, want 1048576", httpx.MaxBodyBytes)
	}
}

func TestMaxBodyAllowsBodyOfExactlyTheLimit(t *testing.T) {
	read, err := readBodyThrough(t, 1048576)
	if err != nil {
		t.Fatalf("read error = %v, want nil", err)
	}
	if read != 1048576 {
		t.Fatalf("read %d bytes, want 1048576", read)
	}
}

func TestMaxBodyRejectsBodyOneByteOverTheLimit(t *testing.T) {
	_, err := readBodyThrough(t, 1048577)
	var tooLarge *http.MaxBytesError
	if !errors.As(err, &tooLarge) {
		t.Fatalf("read error = %v, want *http.MaxBytesError", err)
	}
	if tooLarge.Limit != 1048576 {
		t.Fatalf("limit = %d, want 1048576", tooLarge.Limit)
	}
}
