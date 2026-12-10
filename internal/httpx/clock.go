package httpx

import "time"

// Clock is the explicit time dependency of the client and its cache. Logic
// never calls time.Now() on its own: tests inject a controlled clock so TTL
// and freshness behaviour is deterministic.
type Clock interface {
	Now() time.Time
}

// systemClock reads the wall clock. It is the leaf of the dependency: nothing
// else in the package calls time.Now().
type systemClock struct{}

// SystemClock returns the Clock backed by the real wall clock.
func SystemClock() Clock { return systemClock{} }

func (systemClock) Now() time.Time { return time.Now() }

// NewCache accepts a nil clock and falls back to the system clock, so callers
// that do not care about determinism can write NewCache(nil).
func normalizeClock(c Clock) Clock {
	if c == nil {
		return SystemClock()
	}
	return c
}
