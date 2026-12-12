//go:build live

package bdns

import (
	"context"
	"testing"
	"time"
)

// TestLiveReadsTheSearch reads the real search once (live runs only under
// -tags live and ALICANTE_LIVE=1, one request per resource, never in PR
// tests, ARRANQUE §10 and SUBV-01 S4): the API must still answer with the
// shape of the captures of 2026-12-12. The emisor rows almost never fall in
// the two first pages of the day, so the empty result is the expected one.
func TestLiveReadsTheSearch(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	feed, err := client.Grants(ctx, Query{})
	if err != nil {
		t.Fatalf("Grants: %v", err)
	}
	if feed.Total == 0 {
		t.Error("the live search served ten-row pages, now it carried 0 rows")
	}
	if feed.PagesRead != 2 {
		t.Errorf("pages read %d, want the bounded two", feed.PagesRead)
	}
	if feed.Last {
		t.Error("the live search of the day is not the last page of the API")
	}
}

// TestLiveReadsADetail reads the real detail of one convocatoria of the
// capture day (one request, one resource): the shape of the detail must
// still be the one the capture pins.
func TestLiveReadsADetail(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	detail, err := client.fetchDetail(ctx, "948274", Query{})
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if detail.CodigoBDNS != "948274" {
		t.Errorf("codigoBDNS %q, want 948274", detail.CodigoBDNS)
	}
}
