package httpx

import "net/http"

// MaxBodyBytes is the largest request body any route accepts (1 MiB).
const MaxBodyBytes = 1 << 20

// MaxBody caps every request body at limit bytes. Reading past the limit
// returns *http.MaxBytesError.
func MaxBody(limit int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, limit)
			next.ServeHTTP(w, r)
		})
	}
}
