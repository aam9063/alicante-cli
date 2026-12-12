//go:build live

package dogv

import (
	"context"
	"testing"
	"time"
)

// TestLiveReadsTheDayNumber reads the real API once (live runs only under
// -tags live and ALICANTE_LIVE=1, one request per endpoint, never in PR
// tests, ARRANQUE §10): the day of the SPIKE-05 capture must still answer
// with the same shape.
func TestLiveReadsTheDayNumber(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	day, err := client.Announcements(ctx, "2026-12-10", Query{})
	if err != nil {
		t.Fatalf("Announcements: %v", err)
	}
	if day.Date != "2026-12-10" || day.Number != "10511" {
		t.Errorf("Date/Number %q/%q, want 2026-12-10/10511", day.Date, day.Number)
	}
	if day.Total != 62 {
		t.Errorf("Total %d, want the 62 dispositions of the capture day", day.Total)
	}
}
