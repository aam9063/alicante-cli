//go:build live

package aire

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestLiveFetchesTheReadings reads the real portal once (live runs only
// under -tags live, one request, never in PR tests, AGENTS.md §2): the CSV
// of the last 2000 rows decodes and the Alicante stations are there.
func TestLiveFetchesTheReadings(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	feed, err := client.Fetch(ctx, Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(feed.Readings) == 0 {
		t.Fatal("the live dataset served no Alicante reading")
	}
	for _, r := range feed.Readings {
		if !strings.HasPrefix(r.Station.Code, "03014") {
			t.Errorf("reading of station %s entered, and only 03014* may enter (S4)", r.Station.Code)
		}
		if r.Value == "" || r.Value == "Sin datos" {
			t.Errorf("reading %s entered without a value (S5)", r.ID)
		}
		if r.Date == "" || r.Time == "" {
			t.Errorf("reading %s lost the fecha/hora the source publishes (S5)", r.ID)
		}
		if r.Source != SourceID || r.SourceURL != DataURL {
			t.Errorf("reading %s carries source %q / %q", r.ID, r.Source, r.SourceURL)
		}
	}
}
