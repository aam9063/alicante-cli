//go:build live

package movilidad

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestLiveBusFetchesTheNAPFeed runs the two-step NAP flow against the real
// API once (live runs only under -tags live, never in PR tests, ARRANQUE
// §10). The credential is read from ALICANTE_NAP_TOKEN and nowhere else: the
// test skips cleanly when the variable is not set, and the token and the
// presigned URL are never printed or logged — a failure names the dataset
// page, whose host and path a diagnosis needs, never the signature the link
// carries (JD-A-001; the client redacts its own errors the same way).
func TestLiveBusFetchesTheNAPFeed(t *testing.T) {
	token := os.Getenv("ALICANTE_NAP_TOKEN")
	if token == "" {
		t.Skip("ALICANTE_NAP_TOKEN no está definida: la captura en vivo del NAP necesita la credencial del dueño")
	}
	client := NewBusClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	feed, err := client.Fetch(ctx, BusQuery{})
	if err != nil {
		t.Fatalf("Fetch del conjunto 1392: %v", err)
	}
	if len(feed.Routes) == 0 || len(feed.Stops) == 0 || len(feed.Trips) == 0 || len(feed.StopTimes) == 0 {
		t.Fatal("el feed del bus no trajo líneas, paradas, viajes ni pasos")
	}
	if len(feed.ServiceDays) == 0 {
		t.Fatal("el feed del bus no trae días de servicio")
	}
}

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
