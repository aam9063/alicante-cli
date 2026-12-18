//go:build live

package placsp

import (
	"context"
	"testing"
	"time"
)

// TestLiveReadsTheChannel reads the real channel once (live runs only under
// -tags live and ALICANTE_LIVE=1, one request per resource, never in PR
// tests, ARRANQUE §10 and CONT-01 S4): the channel must still answer with the
// shape of the derived capture. The live read of 2026-12-12 answered 403
// outside the owner's session; this test runs where the owner runs it.
func TestLiveReadsTheChannel(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	feed, err := client.Tenders(ctx, Query{})
	if err != nil {
		t.Fatalf("Tenders: %v", err)
	}
	if feed.Total == 0 {
		t.Error("the live channel served 500-entry pages, now it carried 0 entries")
	}
	if feed.ChannelUpdated == "" {
		t.Error("the live channel header carries no updated stamp")
	}
	if feed.NextURL == "" {
		t.Error("the live channel carries no rel=next link: the 500-entry chain is gone")
	}
}
