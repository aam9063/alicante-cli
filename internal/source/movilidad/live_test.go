//go:build live

package movilidad

import (
	"context"
	"testing"
	"time"
)

// TestLiveFetchesTheFeed reads the real timetable once (live runs only under
// -tags live, one download, never in PR tests, ARRANQUE §10): the ZIP parses
// with the files and the counts the capture documents (S2).
func TestLiveFetchesTheFeed(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	feed, err := client.Fetch(ctx, Query{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(feed.Routes) == 0 || len(feed.Stops) == 0 || len(feed.Trips) == 0 || len(feed.StopTimes) == 0 {
		t.Fatal("the live feed did not yield routes, stops, trips and stop times")
	}
	if len(feed.ServiceDays) == 0 {
		t.Fatal("the live feed carries no service days")
	}
}
