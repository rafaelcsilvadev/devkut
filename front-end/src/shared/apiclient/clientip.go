package apiclient

import (
	"context"
	"net"
	"net/http"
)

type clientIPKey struct{}

// WithClientIP returns a context that carries the browser IP for Do to
// forward to the API.
func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, clientIPKey{}, ip)
}

// clientIPFrom returns the IP stored by WithClientIP, or "" when none is set.
func clientIPFrom(ctx context.Context) string {
	ip, _ := ctx.Value(clientIPKey{}).(string)
	return ip
}

// ClientIP returns the host part of the request's peer address. It never
// reads X-Forwarded-For, so a browser cannot choose the IP the API sees.
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
