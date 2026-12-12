//go:build live

package bolsas

import (
	"context"
	"testing"
	"time"
)

// TestLiveFetchesTheListing reads the real listing once (live runs only
// under -tags live, one request, never in PR tests, ARRANQUE §10): the
// listing held one active bolsa on 2026-12-10 (SPIKE-04 §6, P-06: a single
// request, the page is one document with no pagination).
func TestLiveFetchesTheListing(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	listing, err := client.Fetch(ctx, Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	for i, j := range listing.Cards {
		if j.Base.ID == "" || j.Title == "" || j.Status == "" {
			t.Errorf("bolsa %d misses id, title or status", i)
		}
		if j.Year < 2019 || j.Year > 2026 {
			t.Errorf("bolsa %d carries the impossible year %d", i, j.Year)
		}
	}
}
