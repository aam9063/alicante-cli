//go:build live

package oposiciones

import (
	"context"
	"testing"
	"time"
)

// TestLiveFetchesTheListing reads the real listing once (live runs only
// under -tags live, one request, never in PR tests, ARRANQUE §10): the
// listing holds at least the 126 calls the spike counted on 2026-12-10
// (P-06: a single request, the page is one document with no pagination).
func TestLiveFetchesTheListing(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	listing, err := client.Fetch(ctx, Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(listing.Calls) < 126 {
		t.Errorf("the live listing held 126 calls on 2026-12-10, now %d", len(listing.Calls))
	}
	for i, j := range listing.Calls {
		if j.Base.ID == "" || j.Title == "" || j.Status == "" {
			t.Errorf("call %d misses id, title or status", i)
		}
		if j.Year < 2019 || j.Year > 2026 {
			t.Errorf("call %d carries the impossible year %d", i, j.Year)
		}
	}
}
