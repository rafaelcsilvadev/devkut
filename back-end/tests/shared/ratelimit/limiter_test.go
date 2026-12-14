package ratelimit_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"devkurt/back-end/src/shared/ratelimit"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func newClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
}

func TestAllowsUpToLimitThenDenies(t *testing.T) {
	clock := newClock()
	l := ratelimit.New(3, time.Minute, clock.Now)

	for i := 0; i < 3; i++ {
		if ok, _ := l.Allow("k"); !ok {
			t.Fatalf("call %d: ok = false, want true", i+1)
		}
	}
	clock.Advance(20 * time.Second)
	ok, retryAfter := l.Allow("k")
	if ok {
		t.Fatal("4th call: ok = true, want false")
	}
	if retryAfter != 40*time.Second {
		t.Fatalf("retryAfter = %v, want 40s", retryAfter)
	}
}

func TestNewWindowAllowsAgain(t *testing.T) {
	clock := newClock()
	l := ratelimit.New(1, time.Minute, clock.Now)

	l.Allow("k")
	if ok, _ := l.Allow("k"); ok {
		t.Fatal("2nd call in window: ok = true, want false")
	}
	clock.Advance(time.Minute)
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("call after window: ok = false, want true")
	}
}

func TestKeysAreIndependent(t *testing.T) {
	clock := newClock()
	l := ratelimit.New(1, time.Minute, clock.Now)

	l.Allow("a")
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("a 2nd call: ok = true, want false")
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("b 1st call: ok = false, want true")
	}
}

func TestEmptyKeyIsNormalKey(t *testing.T) {
	clock := newClock()
	l := ratelimit.New(2, time.Minute, clock.Now)

	l.Allow("")
	l.Allow("")
	if ok, _ := l.Allow(""); ok {
		t.Fatal("empty key 3rd call: ok = true, want false")
	}
	if ok, _ := l.Allow("x"); !ok {
		t.Fatal("other key: ok = false, want true")
	}
}

func TestSweepEvictsExpiredKeys(t *testing.T) {
	clock := newClock()
	l := ratelimit.New(1, time.Minute, clock.Now)

	l.Allow("a")
	l.Allow("b")
	if got := l.Len(); got != 2 {
		t.Fatalf("Len = %d, want 2", got)
	}
	clock.Advance(time.Minute)
	l.Allow("c")
	if got := l.Len(); got != 1 {
		t.Fatalf("Len after sweep = %d, want 1", got)
	}
}

func TestConcurrentCallsRespectLimit(t *testing.T) {
	clock := newClock()
	l := ratelimit.New(50, time.Minute, clock.Now)

	var allowed atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, _ := l.Allow("k"); ok {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := allowed.Load(); got != 50 {
		t.Fatalf("allowed = %d, want 50", got)
	}
}
