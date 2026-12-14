package ratelimit

import (
	"sync"
	"time"
)

type window struct {
	start time.Time
	count int
}

// Limiter is an in-memory fixed-window counter. A key's window starts at its
// first request.
type Limiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	now       func() time.Time
	entries   map[string]*window
	lastSweep time.Time
}

func New(limit int, windowSize time.Duration, now func() time.Time) *Limiter {
	return &Limiter{
		limit:     limit,
		window:    windowSize,
		now:       now,
		entries:   make(map[string]*window),
		lastSweep: now(),
	}
}

// Allow counts one request for key. When denied, retryAfter is the time left
// in the key's current window.
func (l *Limiter) Allow(key string) (ok bool, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweep(now)

	w, found := l.entries[key]
	if !found || !now.Before(w.start.Add(l.window)) {
		l.entries[key] = &window{start: now, count: 1}
		return true, 0
	}
	if w.count >= l.limit {
		return false, w.start.Add(l.window).Sub(now)
	}
	w.count++
	return true, 0
}

// Len returns the number of tracked keys.
func (l *Limiter) Len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.entries)
}

func (l *Limiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < l.window {
		return
	}
	for k, w := range l.entries {
		if !now.Before(w.start.Add(l.window)) {
			delete(l.entries, k)
		}
	}
	l.lastSweep = now
}
