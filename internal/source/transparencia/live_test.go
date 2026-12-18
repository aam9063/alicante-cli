//go:build live

package transparencia

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestLiveFetchesTheExercise reads the portal once (live runs only under
// -tags live and ALICANTE_LIVE=1, one request per page, never in PR tests,
// ARRANQUE §10): the 2026-12-12 capture's exercise answers with its 37
// documents plus the published modifications of the year.
func TestLiveFetchesTheExercise(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	b, err := client.Fetch(ctx, Query{Year: 2025})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if b.Year != 2025 {
		t.Errorf("year %d, want 2025", b.Year)
	}
	if len(b.Items) < 40 {
		t.Errorf("the live answer carries %d documents, want at least the 47 of the 2026-12-12 capture", len(b.Items))
	}
	chapters := 0
	for i := range b.Items {
		if b.Items[i].ID == "" || b.Items[i].URL == "" || b.Items[i].Title == "" {
			t.Errorf("document %d misses id, title or url: %+v", i, b.Items[i])
		}
		chapters += len(b.Items[i].Chapters)
	}
	if chapters != 17 {
		t.Errorf("the live chapter summaries carry %d chapters, want the 17 (8 ingresos, 9 gastos) of the capture", chapters)
	}
}

// TestLiveListsTheYears reads the listing once and reports the exercises the
// portal publishes, so a later capture knows the years without guessing.
func TestLiveListsTheYears(t *testing.T) {
	client := NewClient("", "0.0-live")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	l, err := client.fetchListing(ctx, Query{})
	if err != nil {
		t.Fatalf("fetchListing: %v", err)
	}
	if l.NewestYear < 2026 {
		t.Errorf("newest year %d, want at least 2026", l.NewestYear)
	}
	var years []string
	for _, e := range l.Entries {
		years = append(years, strconv.Itoa(e.ExerciseYear))
	}
	if !strings.Contains(strings.Join(years, " "), "2018") {
		t.Errorf("the live listing does not name 2018 any more: %v", years)
	}
}
