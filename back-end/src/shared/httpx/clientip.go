package httpx

import (
	"net"
	"net/http"
	"strings"
)

// ClientIP returns the client address of r. By default it is the host part of
// RemoteAddr. When trustForwarded is true and X-Forwarded-For carries a
// non-empty right-most entry, that entry wins: it is the one appended by the
// trusted proxy, while entries on its left are client-controlled.
func ClientIP(r *http.Request, trustForwarded bool) string {
	if trustForwarded {
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			entries := strings.Split(forwarded, ",")
			if last := strings.TrimSpace(entries[len(entries)-1]); last != "" {
				return last
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
