//go:build live

package pleno

import (
	"context"
	"strings"
	"testing"
	"time"
)

// TestLiveFetchesTheIndex reads the real sessions index once (live runs
// only under -tags live, one request, never in PR tests, ARRANQUE §10): the
// page names its year and its cards carry stable `(fecha, sesion)`
// identities (P-06: a single request).
func TestLiveFetchesTheIndex(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	list, err := client.FetchSessions(ctx, Query{})
	if err != nil {
		t.Fatalf("FetchSessions: %v", err)
	}
	if list.Year == 0 {
		t.Fatal("the live index named no year in its heading")
	}
	if len(list.Sessions) < 4 {
		t.Errorf("the live index held 18 sessions in 2026, now %d", len(list.Sessions))
	}
	for i, s := range list.Sessions {
		if !strings.HasPrefix(s.ID, "pleno-") || s.Sesion < 1 || s.AgendaURL == "" {
			t.Errorf("session %d misses identity or orden del día link: %+v", i, s)
		}
		if s.Date.Time().Year() != list.Year {
			t.Errorf("session %d date %s is not in the year %d the page names", i, s.Date.Time(), list.Year)
		}
	}
}
