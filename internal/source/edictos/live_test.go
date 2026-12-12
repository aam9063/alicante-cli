//go:build live

package edictos

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestLiveFetchesTheFeed reads the real feed once (live runs only under
// -tags live, one request, never in PR tests, ARRANQUE §10): the channel and
// its ~80 entries decode with their accents right (P-06: a single request).
func TestLiveFetchesTheFeed(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	feed, err := client.Fetch(ctx, Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if feed.Channel.Title == "" {
		t.Fatal("the live channel has no title")
	}
	if !strings.Contains(feed.Channel.Title, "Tablón") {
		t.Errorf("live channel title %q does not decode its accents", feed.Channel.Title)
	}
	if len(feed.Notices) < 10 {
		t.Errorf("the live feed held ~80 entries on 2026-12-10, now %d", len(feed.Notices))
	}
	for i, n := range feed.Notices {
		if n.ID == "" || n.URL == "" || n.RawTitle == "" {
			t.Errorf("notice %d misses id, url or raw_title", i)
		}
		if n.Category != "municipal" && n.Category != "other_body" {
			t.Errorf("notice %d carries unknown category %q", i, n.Category)
		}
	}
}
