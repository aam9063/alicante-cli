//go:build live

package playas

import (
	"context"
	"testing"
	"time"
)

// TestLiveFetchesTheState reads the real platform once (live runs only under
// -tags live, one request, never in PR tests, AGENTS.md §2): the nine
// beaches decode and the publication instant of the capture shape is there.
func TestLiveFetchesTheState(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	feed, err := client.Fetch(ctx, Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(feed.Beaches) < 9 {
		t.Errorf("the platform served the nine beaches on 2026-12-12, now %d", len(feed.Beaches))
	}
	if feed.Publication == nil {
		t.Error("the live feed carries no FechaRegistro publication instant")
	}
	want := map[string]bool{
		"146": false, "38": false, "36": false, "37": false, "178": false,
		"39": false, "141": false, "35": false, "34": false,
	}
	for _, beach := range feed.Beaches {
		if beach.Name == "" {
			t.Errorf("beach %s carries no name", beach.ID)
		}
		if beach.Source != SourceID || beach.SourceURL != ServiceURL {
			t.Errorf("beach %s carries source %q / %q", beach.Name, beach.Source, beach.SourceURL)
		}
		if _, ok := want[beach.ID]; ok {
			want[beach.ID] = true
		}
	}
	for id, seen := range want {
		if !seen {
			t.Errorf("beach %s of the capture is missing from the live collection", id)
		}
	}
	// Out of season the flag is null (SPIKE-07, 2026-12-12); whatever the
	// season is today, a beach state must never carry an invented value.
	for _, beach := range feed.Beaches {
		if beach.State == nil {
			continue
		}
		if beach.State.PH != nil {
			t.Errorf("beach %s serves a pH the captures never saw", beach.Name)
		}
	}
}
