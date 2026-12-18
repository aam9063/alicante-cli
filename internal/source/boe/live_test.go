//go:build live

package boe

import (
	"context"
	"testing"
	"time"
)

// TestLiveReadsTheSumario reads the real API once (live runs only under
// -tags live and ALICANTE_LIVE=1, one request per endpoint, never in PR
// tests, ARRANQUE §10): the committed day of SPIKE-05 must still answer with
// the same shape.
func TestLiveReadsTheSumario(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	day, err := client.Announcements(ctx, "20261014", Query{})
	if err != nil {
		t.Fatalf("Announcements: %v", err)
	}
	if day.Date != "20261014" {
		t.Errorf("Date %q, want 20261014", day.Date)
	}
	if day.Total == 0 {
		t.Error("the live sumario held 128 items on 2026-10-14, now 0")
	}
	if len(day.Items) != 1 || day.Items[0].ID != "BOE-A-2026-21368" {
		t.Errorf("the Ayuntamiento announcement of the capture day is gone: %+v", day.Items)
	}
}
