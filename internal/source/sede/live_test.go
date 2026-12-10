//go:build live

package sede

import (
	"context"
	"testing"
	"time"
)

// TestLiveFetchesTheCalendar reads the real page once (live runs only under
// -tags live, one request, never in PR tests, ARRANQUE §10): the published
// year decodes and its listed days carry dates and names (SPIKE-02 §5).
func TestLiveFetchesTheCalendar(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cal, err := client.Fetch(ctx, Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(cal.Years) == 0 {
		t.Fatal("the live page publishes no year of calendar")
	}
	if len(cal.Holidays) < 10 {
		t.Errorf("the live page listed 14 days of 2026 on 2026-12-10, now %d", len(cal.Holidays))
	}
	for i, h := range cal.Holidays {
		if h.Date.String() == "0001-01-01" || h.Name == "" {
			t.Errorf("holiday %d misses date or name", i)
		}
	}
}
