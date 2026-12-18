//go:build live

package eco

import (
	"context"
	"testing"
	"time"
)

// TestLiveFetchesThePage reads the real page once (live runs only under
// -tags live and ALICANTE_LIVE=1, one request, never in PR tests, AGENTS.md
// §2): the two ecoparque locations, the two waste lists and the ecopunto
// link the notice repeats are still published.
func TestLiveFetchesThePage(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	page, err := client.Fetch(ctx, Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(page.Parks) != 2 {
		t.Errorf("the live page publishes %d ecoparque locations, want the 2 of the 2026-12-13 capture", len(page.Parks))
	}
	for i, p := range page.Parks {
		if p.Location == "" || p.Hours == "" {
			t.Errorf("park %d misses location or hours: %+v", i, p)
		}
		if len(p.NonHazardous) == 0 || len(p.Hazardous) == 0 {
			t.Errorf("park %d misses a waste list: %+v", i, p)
		}
	}
	if page.EcopointURL == "" {
		t.Error("the live page carries no ecopunto link")
	}
}
