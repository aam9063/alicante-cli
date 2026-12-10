package httpx

import (
	"sync"
	"time"
)

// cacheKey namespaces entries per source: two sources over the same URL do
// not share data.
type cacheKey struct {
	source string
	url    string
}

// cacheEntry stores the result as it was fetched.
type cacheEntry struct {
	result Result
}

// Cache is the in-memory per-source TTL cache of httpx (ARRANQUE §7.2). It is
// safe for concurrent use. The TTL is supplied by the caller on each request,
// so the same entry can be served under different freshness policies.
type Cache struct {
	clock   Clock
	mu      sync.Mutex
	entries map[cacheKey]cacheEntry
}

// NewCache creates a cache. A nil clock falls back to the system clock.
func NewCache(clock Clock) *Cache {
	return &Cache{
		clock:   normalizeClock(clock),
		entries: make(map[cacheKey]cacheEntry),
	}
}

// get returns the entry only while it is within its TTL. An expired entry
// yields ok=false so the caller refetches; use peek to serve it anyway.
func (c *Cache) get(source, url string, ttl time.Duration, now time.Time) (Result, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[cacheKey{source, url}]
	if !ok {
		return Result{}, false
	}
	if ttl > 0 && now.Sub(entry.result.RetrievedAt) >= ttl {
		return Result{}, false
	}
	return c.withFreshness(entry.result, now), true
}

// peek returns the entry regardless of its age, with the stale flag set when
// it is past its TTL. It backs --offline: stale data is better than no data,
// as long as the caller says so.
func (c *Cache) peek(source, url string, ttl time.Duration, now time.Time) (Result, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[cacheKey{source, url}]
	if !ok {
		return Result{}, false
	}
	res := c.withFreshness(entry.result, now)
	if ttl > 0 && now.Sub(entry.result.RetrievedAt) >= ttl {
		res.Stale = true
	}
	return res, true
}

// set stores a freshly fetched result. The body is copied: the caller keeps
// its own slice and must not be able to corrupt the stored entry by mutating
// it. Cached metadata is reset so the stored copy always describes the moment
// of the fetch.
//
// TODO(CORE-03): the map is unbounded; size limits and eviction are a later
// task, not a policy invented here.
func (c *Cache) set(source, url string, res Result) {
	res.Body = append([]byte(nil), res.Body...)
	res.FromCache = false
	res.AgeSeconds = 0
	res.Stale = false
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[cacheKey{source, url}] = cacheEntry{result: res}
}

// withFreshness recomputes the freshness metadata of a cached copy against
// now and serves a defensive copy of the body, so a caller that mutates its
// result cannot corrupt the stored entry.
func (c *Cache) withFreshness(res Result, now time.Time) Result {
	res.Body = append([]byte(nil), res.Body...)
	res.FromCache = true
	res.Stale = false
	age := now.Sub(res.RetrievedAt)
	if age < 0 {
		age = 0
	}
	res.AgeSeconds = int(age / time.Second)
	return res
}
